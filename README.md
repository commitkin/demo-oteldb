# OTelDB remote-write configuration replay

This historical demo covers local configuration decoding only. No HTTP server, ingestion, storage or benchmark runs. See [OTelDB PR 1432](https://github.com/oteldb/oteldb/pull/1432) for the reported effect on older samples.

## Consumer

The production Go files in otelcolmod/prometheusremotewritereceiver, prometheusremotewrite, internal/prompb and internal/xsync are unchanged from [OTelDB f169ea9465eb](https://github.com/oteldb/oteldb/tree/f169ea9465eb4ec75e8562ce1d1009c9a392c885), the first parent of the fix. The receiver embeds confighttp.ServerConfig. Its factory sets the default time threshold to 24 hours.

The [original test](https://github.com/oteldb/oteldb/blob/fe599797fa486b43ccbaaef9d88a74571e4bbc60/otelcolmod/prometheusremotewritereceiver/config_custom_test.go) arrived with the October 26 fix. This replay takes only TestConfigUnmarshalCustomFields and removes its keepalive input and the two assertions on Keepalive because the parent has no such field. The endpoint and time_threshold inputs and assertions are unchanged. The same adapted test runs in all four attempts.

The standalone graph starts with the pre-fix go.mod and go.sum, removes the tool block, then uses go mod tidy and go mod download all for this source subset. It keeps the original module identity, confighttp v0.159.0 requirement and confmap v1.65.0. Go 1.27.5 runs the following selection with a fresh test run.

    go test -v -run '^TestConfigUnmarshalCustomFields$' ./otelcolmod/prometheusremotewritereceiver

## Producer

[Collector PR 15308](https://github.com/open-telemetry/opentelemetry-collector/pull/15308) introduced ServerConfig.Unmarshal on August 24. [The demo](https://github.com/commitkin/demo-confighttp) lifts config/confighttp to the root, omits its separate xconfighttp module and includes the root LICENSE. The Go files, go.mod and go.sum are unchanged. The producer's relative replacements do not apply in a dependent module.

| Collector source | Demo commit |
| --- | --- |
| 14e28ceff70800fd2da305a30625b8de1eed4433 | ab4817f0a5af96fb1280a69cb3c3db5a6a64f0f2 |
| 3c16cbc614bc9d145f514d374b2bf7b77c10e08f | fb932af0d0074eca33d3b63ae7b0901751ea4b0e |

Commitkin packages each revision as a module ZIP and replaces only go.opentelemetry.io/collector/config/confighttp with its verified contents for that attempt. The selected version label remains v0.159.0. Compare artifact hashes to identify the code actually loaded.

The separate control changes only [config.go](https://github.com/oteldb/oteldb/blob/fe599797fa486b43ccbaaef9d88a74571e4bbc60/otelcolmod/prometheusremotewritereceiver/config.go) to the version in OTelDB fe599797fa48, which decodes the receiver fields and then calls the HTTP decoder.
