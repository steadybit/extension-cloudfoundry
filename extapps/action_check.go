// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extapps

import (
	"context"
	"fmt"
	"time"

	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-cloudfoundry/extclient"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
)

const (
	stateCheckModeAllTheTime  = "allTheTime"
	stateCheckModeAtLeastOnce = "atLeastOnce"
)

type checkAppAction struct{}

type CheckAppState struct {
	AppGUID           string
	AppName           string
	End               time.Time
	ExpectedState     string
	StateCheckMode    string
	StateCheckSuccess bool
	FailEarly         bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
}

var (
	_ action_kit_sdk.Action[CheckAppState]           = (*checkAppAction)(nil)
	_ action_kit_sdk.ActionWithStatus[CheckAppState] = (*checkAppAction)(nil)
)

func NewCheckAppAction() action_kit_sdk.Action[CheckAppState] {
	return &checkAppAction{}
}

func (a *checkAppAction) NewEmptyState() CheckAppState {
	return CheckAppState{}
}

func (a *checkAppAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", TargetType),
		Label:       "Check app state",
		Description: "Check the state of a Cloud Foundry application over time.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(targetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType: TargetType,
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "App name",
					Description: new("Find app by name"),
					Query:       "cloudfoundry.app.name=\"\"",
				},
				{
					Label:       "Space and app name",
					Description: new("Find app by space and name"),
					Query:       "cloudfoundry.space.name=\"\" AND cloudfoundry.app.name=\"\"",
				},
			}),
		}),
		Technology:  new("Cloud Foundry"),
		Category:    new("State"),
		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new("How long to check the app state."),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Required:     new(true),
				Order:        new(0),
			},
			{
				Name:         "expectedState",
				Label:        "Expected state",
				Description:  new("The expected app state during the check."),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(AppStateStarted),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "Started",
						Value: AppStateStarted,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Stopped",
						Value: AppStateStopped,
					},
				}),
				Required: new(true),
				Order:    new(1),
			},
			{
				Name:         "stateCheckMode",
				Label:        "Check mode",
				Description:  new("Should the step succeed if the expected state is observed at least once or all the time?"),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(stateCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: stateCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: stateCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
				Order:    new(2),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating state is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
				Order:        new(3),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "Cloud Foundry app state",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "metric.id",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "metric.id",
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: "state",
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: "tooltip",
				},
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("500ms"),
		}),
	}
}

func (a *checkAppAction) Prepare(_ context.Context, state *CheckAppState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	appGUID := request.Target.Attributes["cloudfoundry.app.guid"]
	if len(appGUID) == 0 {
		return nil, fmt.Errorf("target is missing cloudfoundry.app.guid attribute")
	}
	appName := request.Target.Attributes["cloudfoundry.app.name"]

	duration := request.Config["duration"].(float64)
	expectedState := fmt.Sprintf("%v", request.Config["expectedState"])

	var stateCheckMode string
	if request.Config["stateCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["stateCheckMode"])
	}

	state.AppGUID = appGUID[0]
	if len(appName) > 0 {
		state.AppName = appName[0]
	}
	state.End = time.Now().Add(time.Millisecond * time.Duration(duration))
	state.ExpectedState = expectedState
	state.StateCheckMode = stateCheckMode
	state.StateCheckSuccess = false
	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	return nil, nil
}

func (a *checkAppAction) Start(_ context.Context, state *CheckAppState) (*action_kit_api.StartResult, error) {
	statusResult, err := checkAppStatus(state)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (a *checkAppAction) Status(_ context.Context, state *CheckAppState) (*action_kit_api.StatusResult, error) {
	return checkAppStatus(state)
}

func checkAppStatus(state *CheckAppState) (*action_kit_api.StatusResult, error) {
	now := time.Now()

	client := extclient.NewClient()
	app, err := client.GetApp(context.Background(), state.AppGUID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app state: %w", err)
	}

	currentState := app.State
	completed := now.After(state.End)
	isExpected := currentState == state.ExpectedState

	var checkError *action_kit_api.ActionKitError

	if state.StateCheckMode == stateCheckModeAllTheTime {
		if !isExpected {
			if state.FailEarly {
				// Fail as soon as a deviating state is observed (present tense - it is deviating now).
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("App \"%s\" is in state \"%s\", expected \"%s\"",
						state.AppName, currentState, state.ExpectedState),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			} else {
				// Keep collecting events and remember the deviation to report it at the end of the
				// step (past tense - the state may have recovered by the time this is reported).
				state.DeviationSeen = true
				state.DeviationTitle = fmt.Sprintf("App \"%s\" was in state \"%s\", expected \"%s\".",
					state.AppName, currentState, state.ExpectedState)
			}
		}
		if !state.FailEarly && completed && state.DeviationSeen {
			checkError = new(action_kit_api.ActionKitError{
				Title:  state.DeviationTitle,
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
	} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
		if isExpected {
			state.StateCheckSuccess = true
		}
		if completed && !state.StateCheckSuccess {
			checkError = new(action_kit_api.ActionKitError{
				Title: fmt.Sprintf("App \"%s\" never reached state \"%s\" during check duration",
					state.AppName, state.ExpectedState),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
	}

	metrics := []action_kit_api.Metric{
		*toAppStateMetric(state, currentState, now),
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toAppStateMetric(state *CheckAppState, currentState string, now time.Time) *action_kit_api.Metric {
	tooltip := fmt.Sprintf("State: %s", currentState)

	var metricState string
	if currentState == state.ExpectedState {
		metricState = "success"
	} else {
		metricState = "danger"
	}

	metricId := fmt.Sprintf("%s - Expected: %s", state.AppName, state.ExpectedState)

	return new(action_kit_api.Metric{
		Name: new("cf_app_state"),
		Metric: map[string]string{
			"metric.id": metricId,
			"state":     metricState,
			"tooltip":   tooltip,
		},
		Timestamp: now,
		Value:     0,
	})
}
