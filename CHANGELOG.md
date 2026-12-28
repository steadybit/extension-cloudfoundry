# Changelog

## Unreleased

- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.20

### Dependency updates

- github.com/cenkalti/backoff/v5 v5.0.3 (removed)
- github.com/klauspost/compress v1.20.5 → v1.21.0
- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19
- github.com/steadybit/extension-kit v1.13.4 → v1.13.7
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.47.0 → v1.48.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/sys v0.50.0 → v0.51.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)

## v1.0.19

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.0.18

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: prefill query labels name what the query is filled with, without a leading "By" (e.g. "Prefill query with: App name")
- fix: the check mode parameter is called "Check mode", like in the other checks, and the widget is titled "Cloud Foundry app state"
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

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