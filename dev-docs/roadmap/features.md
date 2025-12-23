# Features for Service Mesh

Set of features to attempt and which subsets are considered core vs extensions

## Core

### Metrics

The Service Mesh must generate metrics for API calls. Metrics include information that will allow users to view/plot

1. Counts: how many times an API has been called
1. Start/end timestamps: timestamp of request coming in and timestamp of response going out (if you want to have duration as well that's fine)
1. error rate: percentage of calls that were errors vs successes. Should be able to plot/see number of reqeust for 200, 300, 404 etc.
1. Request size
1. Response size

To get an idea of some of the standard metrics see

- <https://istio.io/latest/docs/reference/config/metrics/#metrics>

If time allows we could include the POD related metrics like

- CPU
- Network
- MEM
- DISK

### Logs

These must follow OpenTelemetry (essentially JSON file with some required JSON fields).

1. API request and arguments send
1. API response and response send
1. Exceptions/error messages

It would be nice if we can enable tracing with IDs.

- <https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/observability/tracing>

## Extensions

1. Sampling of logs. Instead of logging each entry I want to the option to log a percentage of the traffic.
1. Traffic Control: i
    - split traffic to different Service Versions  (A/B testing)
1. Deployment modes
    - Canary deployments <https://wa.aws.amazon.com/wellarchitected/2020-07-02T19-33-23/wat.concept.canary-deployment.en.html>
    - Blue Gree Deployment
    - Shadow: second fleet that copies requests over for testing/QA/ etc.

## Refs

- Grafana Alloy <https://grafana.com/docs/loki/latest/send-data/alloy/>
- Grafan Loki <https://grafana.com/oss/loki/>
- Prometheus <https://prometheus.io/docs/instrumenting/pushing/>
