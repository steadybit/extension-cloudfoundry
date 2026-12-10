# Changelog

## Unreleased

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: prefill query labels name what the query is filled with, without a leading "By" (e.g. "Prefill query with: Table name")
- fix: the check mode parameter is called "Check mode", like in the other checks, and the widget is titled "Cloud Foundry app state"
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

## v1.0.17

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: stop passing the unused token to ghcr-cleanup (#44)
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.0.16

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump the steadybit group with 2 updates
- ci: restart test environments without the deployer token (#41)
- ci: stop passing unused secrets to the shared workflow (#40)

## v1.0.15

- chore(deps): bump the steadybit group with 2 updates

## v1.0.14

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show Fail early with the other check settings
- feat: the app state check shows Fail early with the other check settings

## v1.0.13

- chore(deps): bump action_kit_test to v1.4.13 (#34)
- chore(deps): bump github.com/KimMachineGun/automemlimit
- feat: support Cloud Foundry with self-signed certificates (#33)

## v1.0.12

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.0.11

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.10

- Add OpenTelemetry tracing support
- Update dependencies

## v1.0.9

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.0.8

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine

## v1.0.7

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1

## v1.0.6

- chore(deps): bump steadybit kits and drop Go patch pin (#23)
- chore(deps): bump steadybit kits and drop Go patch pin (#24)

## v1.0.5

- Add a "Fail early" option to the app state check. When enabled (the default, matching the previous behavior), the check fails as soon as a deviating state is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step (with a past-tense message, since the state may have recovered by then).
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump go to 1.26.5 (#20)
- chore(deps): update dependencies
- chore: add Claude Code workflows (#15)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- feat(app state check): add fail early option (#16)
- feat: support filtering targets out of discovery
- fix: emit the app state metric immediately on Start (#22)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#21)

## v1.0.4

- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#11)

## v1.0.3

- chore(deps): bump alpine from 3.23 to 3.24

## v1.0.2

- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.0.1

 - Update to Go 1.26.3 and bump dependencies

## v1.0.0

 - Initial release