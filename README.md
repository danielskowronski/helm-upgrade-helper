# HUH - Helm Upgrade Helper

Simple tool helping with Helm release upgrades.

Enumerates Helm releases in current Kubernetes context, checks references to [Artifact Hub](https://artifacthub.io) IDs found in local config or release description and finds if updates are available. Results are presented in Markdown table, which can be used in SysOps logbook of manual operations in tools like Obsidian or just directly in Git.

## Configuration

### Kubernetes context

Helm SDK is used, therefore all environment variables (and default values) work the same way as in `helm` CLI. This means that HUH will see all releases printed by `helm list -A`.

### Mapping to Artifact Hub

Unfortunately, Helm charts do not offer native way to indicate update channel.

While Artifact Hub introduces [some annotations on charts](https://artifacthub.io/docs/topics/annotations/helm/), none of those indicate AH's organization and chart name. Heuristic searching in AH based on description, links to repositories or image names is possible, but fails spectacularly if there are forks.

Therefore, manually defined stable mapping from release (k8s namespace and name) to AH Helm Chart (org and name) is required.

Helm CLI and SDK offer ability to set release description and labels, but some wrappers like TF `helm_release` do not allow setting labels. Therefore, for now, this tools supports reading `AHID=org/name` from release description (can be inserted anywhere in description text, as long as it matches regular expression `AHID=([a-zA-Z0-9\-]+/[a-zA-Z0-9\-]+)`). This is compatible with IaaC approach and only needs to be commited once.

Additionally, mappings can be set in configuration file in `known` section. This is useful for clusters where even such minor change is undesired.

### Rest of configuration

Configuration is read from YAML file, which can be overridden with env variables.

File path is read from `HUH_CONFIG` and by default it's `~/.config/huh/config.yaml`. It can be further overridden with `-config` CLI flag.

Config file looks like that:

```yaml
known:
  "k8s-namespace/k8s-release-name-1": "ah-org/ah-name-1"
  "k8s-namespace/k8s-release-name-2": "ah-org/ah-name-2"
ignored:
  "k8s-namespace/k8s-release-name-3": "whatever"
chartAgeWarningDays: 180  # not implemented yet
releaseGracePeriodDays: 0 # not implemented yet
report:
  showHeader: true
  headerText: "## HUH Report"
  showOnlyActionable: false
  showUnknown: false
  showLinks: true
  showActionColumns: true 
```

Detailed description and env variable names are in [cmd/huh/config.go](./cmd/huh/config.go)

### Precedence of release mappings

1. Release marked as ignored is always ignored from queries to AH and outputs (useful for ones managed by FluxCD or local containers for extra resources)
2. Release with known AH ID from config file uses it
3. Release not on the list has description parsed for `AHID=org/name`, found name is used for API queries
4. Release still not found is marked as unknown and only shown if `report.showUnknown` is set to `true`

This design aims at having all releases tagged by Helm manager (via description) so local config file can be empty (except for ignore list). Local overrides are available for systems with no ability to update description.

---

## Behaviour

### Ordering

Data is stored by urgency and impact of changes required. Already updated charts (if not hidden by config) appear on bottom.

### Data returned

Current scope:

1. namespace - k8s namespace of Helm release
2. release - name of Helm release
3. chart - AH org and chart name, can be set to render as Markdown link to AH website
4. live version - version of chart which is deployed
5. latest version - latest available chart version
6. chart updated - when chart was last published
7. "to do" use *modern hieroglyphs*:
   1. 💰 - chart deceptively changed availability from true open source to [fauxpen source](https://fauxpensource.org), like `bitnami`
   2. 🛡️ - chart is marked as having security fix
   3. ⬆️⬆️⬆️ - major version difference
   4. ⬆️⬆️ - minor version difference
   5. ⬆️ - patch version difference
   6. ⬅️ - other version mismatch (e.g. when versions are not semantic)
   7. ✅ - version matches latest
   8. ❓ - unknown chart

Future scope:

1. live and latest app version
2. likely-abandoned charts (publish date)
3. age of release
4. changelog between version (in JSON and Markdown as separate list)
5. additional "to do" as list of flags instead of human-readable text (in JSON)

### Logging

Not yet implemented

### Caching

Not yet implemented

---

## Usage

### Installation

```bash
go install github.com/danielskowronski/helm-upgrade-helper/cmd/huh@latest
huh
```

### CLI

```
Usage of huh:
  -config string
        Path to the config file (default "~/.config/huh/config.yaml")
  -output string
        Output format: table, discovery (default "table")
```

Log level can be changed with yaml `logLevel` or env variable `LOG_LEVEL` set to `debug`/`info`/`warn`/`error`. Logs are sent to STDERR, so STDOUT can be piped out to file.

### Formats

Tool supports multiple output formats: `discovery` and `table`.

`discovery` discovers Helm releases and generates `config.yaml` template, useful to bootstrap local configuration.

`table` generates Markdown table. It can be customzied with `config.yaml` or env variables.

More formats like JSON, HTML or nicer CLI table will be added later. Saving to predetermined file on disk (to make copy-paste easier) will also be added.

### Examples

#### Smallest table, useful for CLI

```bash
REPORT_SHOW_LINKS=false REPORT_SHOW_ACTION_COLUMNS=false huh
```

```
## HUH Report

|     NAMESPACE     |           RELEASE            |                       CHART                       | LIVE VERSION  | LATEST VERSION | CHART UPDATED | TO DO |
|:-----------------:|:----------------------------:|:-------------------------------------------------:|:-------------:|:--------------:|:-------------:|:-----:|
|   multus-system   |          multus-cni          |                bitnami/multus-cni                 |    2.2.21     |     2.2.21     |  2025-08-14   |  💰   |
|  home-assistant   |         ha-recorder          |               bitnami/postgresql-ha               |    16.3.2     |     16.3.2     |  2025-08-26   |  💰   |
|   multus-system   |         whereabouts          |                bitnami/whereabouts                |    1.2.19     |     1.2.19     |  2025-08-14   |  💰   |
|  kyverno-system   |   kyverno-policy-reporter    |          policy-reporter/policy-reporter          |     3.7.4     |     3.8.1      |  2026-07-08   |  ⬆️⬆️   |
|        vm         |              vm              |    victoriametrics/victoria-metrics-k8s-stack     |    0.85.10    |     0.86.0     |  2026-07-08   |  ⬆️⬆️   |
|        vm         |            vm-crd            |  victoriametrics/victoria-metrics-operator-crds   |    0.12.0     |     0.13.1     |  2026-07-08   |  ⬆️⬆️   |
|    flux-system    |    flux-instance-homeflux    |            flux-instance/flux-instance            |    0.53.0     |     0.54.1     |  2026-07-08   |  ⬆️⬆️   |
|    flux-system    |        flux-operator         |            flux-operator/flux-operator            |    0.53.0     |     0.54.1     |  2026-07-08   |  ⬆️⬆️   |
|  traefik-system   |           authelia           |                 authelia/authelia                 |    0.10.25    |     0.11.6     |  2026-05-26   |  ⬆️⬆️   |
|  kyverno-system   |       kyverno-policies       |             kyverno/kyverno-policies              |     3.5.2     |     3.8.2      |  2026-07-10   |  ⬆️⬆️   |
|  traefik-system   |         cert-manager         |             cert-manager/cert-manager             |    v1.20.3    |     1.21.0     |  2026-07-09   |  ⬆️⬆️   |
| monitoring-system |    kube-prometheus-stack     |    prometheus-community/kube-prometheus-stack     |    87.10.1    |    87.12.4     |  2026-07-10   |  ⬆️⬆️   |
|  traefik-system   |           traefik            |                  traefik/traefik                  |    41.0.1     |     41.0.2     |  2026-07-06   |   ⬆️   |
|      netbox       |            netbox            |                   netbox/netbox                   |    8.3.30     |     8.3.34     |  2026-07-09   |   ⬆️   |
|  home-assistant   | home-assistant-matter-server |  charts-derwitt-dev/home-assistant-matter-server  |    4.1.24     |     4.1.26     |  2026-07-10   |   ⬆️   |
|  kyverno-system   |           kyverno            |                  kyverno/kyverno                  |     3.8.1     |     3.8.2      |  2026-07-10   |   ⬆️   |
| monitoring-system |            mktxp             |                   obeone/mktxp                    |    1.1.10     |     1.1.10     |  2026-07-04   |  ✅   |
| monitoring-system |            kepler            |                   kepler/kepler                   |     0.6.1     |     0.6.1      |  2025-07-14   |  ✅   |
|      velero       |     snapshot-controller      |        piraeus-charts/snapshot-controller         |     5.1.1     |     5.1.1      |  2026-06-15   |  ✅   |
|  home-assistant   |        home-assistant        |             helm-hass/home-assistant              |    0.3.69     |     0.3.69     |  2026-07-04   |  ✅   |
|  home-assistant   |             emqx             |                emqx-operator/emqx                 |     5.8.9     |     5.8.9      |  2025-12-31   |  ✅   |
|      default      |         echo-server          |                ealenn/echo-server                 |     0.5.0     |     0.5.0      |  2022-07-17   |  ✅   |
|      metallb      |           metallb            |                  metallb/metallb                  |    0.16.1     |     0.16.1     |  2026-05-27   |  ✅   |
| monitoring-system | prometheus-blackbox-exporter | prometheus-community/prometheus-blackbox-exporter |    11.15.1    |    11.15.1     |  2026-06-30   |  ✅   |
|      metallb      |           podinfo            |                  podinfo/podinfo                  |    6.14.0     |     6.14.0     |  2026-06-18   |  ✅   |
|  longhorn-system  |           longhorn           |                 longhorn/longhorn                 |    1.12.0     |     1.12.0     |  2026-06-02   |  ✅   |
|  traefik-system   |      cert-manager-crds       |            wiremind/cert-manager-crds             |    1.20.0     |     1.20.0     |  2026-03-16   |  ✅   |
| monitoring-system |        helm-exporter         |              sstarcher/helm-exporter              | 1.3.0+109c2ba | 1.3.0+109c2ba  |  2025-11-27   |  ✅   |
|      velero       |            velero            |                vmware-tanzu/velero                |    12.1.0     |     12.1.0     |  2026-06-25   |  ✅   |
|  traefik-system   |           homepage           |            m0nsterrr-homepage/homepage            |    4.13.0     |     4.13.0     |  2026-06-15   |  ✅   |
```

#### Full Markdown table for use in Obsidian

```bash
huh
```

|     NAMESPACE     |           RELEASE            |                                                                    CHART                                                                    | LIVE VERSION  | LATEST VERSION | CHART UPDATED | TO DO | UPGRADE DATE | NOTES |
|:-----------------:|:----------------------------:|:-------------------------------------------------------------------------------------------------------------------------------------------:|:-------------:|:--------------:|:-------------:|:-----:|:------------:|:-----:|
|   multus-system   |          multus-cni          |                                [bitnami/multus-cni](https://artifacthub.io/packages/helm/bitnami/multus-cni)                                |    2.2.21     |     2.2.21     |  2025-08-14   |  💰   |           |       |
|  home-assistant   |         ha-recorder          |                             [bitnami/postgresql-ha](https://artifacthub.io/packages/helm/bitnami/postgresql-ha)                             |    16.3.2     |     16.3.2     |  2025-08-26   |  💰   |           |       |
|   multus-system   |         whereabouts          |                               [bitnami/whereabouts](https://artifacthub.io/packages/helm/bitnami/whereabouts)                               |    1.2.19     |     1.2.19     |  2025-08-14   |  💰   |           |       |
|  kyverno-system   |   kyverno-policy-reporter    |                   [policy-reporter/policy-reporter](https://artifacthub.io/packages/helm/policy-reporter/policy-reporter)                   |     3.7.4     |     3.8.1      |  2026-07-08   |  ⬆️⬆️   |           |       |
|        vm         |              vm              |        [victoriametrics/victoria-metrics-k8s-stack](https://artifacthub.io/packages/helm/victoriametrics/victoria-metrics-k8s-stack)        |    0.85.10    |     0.86.0     |  2026-07-08   |  ⬆️⬆️   |           |       |
|        vm         |            vm-crd            |    [victoriametrics/victoria-metrics-operator-crds](https://artifacthub.io/packages/helm/victoriametrics/victoria-metrics-operator-crds)    |    0.12.0     |     0.13.1     |  2026-07-08   |  ⬆️⬆️   |           |       |
|    flux-system    |    flux-instance-homeflux    |                       [flux-instance/flux-instance](https://artifacthub.io/packages/helm/flux-instance/flux-instance)                       |    0.53.0     |     0.54.1     |  2026-07-08   |  ⬆️⬆️   |           |       |
|    flux-system    |        flux-operator         |                       [flux-operator/flux-operator](https://artifacthub.io/packages/helm/flux-operator/flux-operator)                       |    0.53.0     |     0.54.1     |  2026-07-08   |  ⬆️⬆️   |           |       |
|  traefik-system   |           authelia           |                                 [authelia/authelia](https://artifacthub.io/packages/helm/authelia/authelia)                                 |    0.10.25    |     0.11.6     |  2026-05-26   |  ⬆️⬆️   |           |       |
|  kyverno-system   |       kyverno-policies       |                          [kyverno/kyverno-policies](https://artifacthub.io/packages/helm/kyverno/kyverno-policies)                          |     3.5.2     |     3.8.2      |  2026-07-10   |  ⬆️⬆️   |           |       |
|  traefik-system   |         cert-manager         |                         [cert-manager/cert-manager](https://artifacthub.io/packages/helm/cert-manager/cert-manager)                         |    v1.20.3    |     1.21.0     |  2026-07-09   |  ⬆️⬆️   |           |       |
| monitoring-system |    kube-prometheus-stack     |        [prometheus-community/kube-prometheus-stack](https://artifacthub.io/packages/helm/prometheus-community/kube-prometheus-stack)        |    87.10.1    |    87.12.4     |  2026-07-10   |  ⬆️⬆️   |           |       |
|  traefik-system   |           traefik            |                                   [traefik/traefik](https://artifacthub.io/packages/helm/traefik/traefik)                                   |    41.0.1     |     41.0.2     |  2026-07-06   |   ⬆️   |           |       |
|      netbox       |            netbox            |                                     [netbox/netbox](https://artifacthub.io/packages/helm/netbox/netbox)                                     |    8.3.30     |     8.3.34     |  2026-07-09   |   ⬆️   |           |       |
|  home-assistant   | home-assistant-matter-server |   [charts-derwitt-dev/home-assistant-matter-server](https://artifacthub.io/packages/helm/charts-derwitt-dev/home-assistant-matter-server)   |    4.1.24     |     4.1.26     |  2026-07-10   |   ⬆️   |           |       |
|  kyverno-system   |           kyverno            |                                   [kyverno/kyverno](https://artifacthub.io/packages/helm/kyverno/kyverno)                                   |     3.8.1     |     3.8.2      |  2026-07-10   |   ⬆️   |           |       |
| monitoring-system |            mktxp             |                                      [obeone/mktxp](https://artifacthub.io/packages/helm/obeone/mktxp)                                      |    1.1.10     |     1.1.10     |  2026-07-04   |  ✅   |           |       |
| monitoring-system |            kepler            |                                     [kepler/kepler](https://artifacthub.io/packages/helm/kepler/kepler)                                     |     0.6.1     |     0.6.1      |  2025-07-14   |  ✅   |           |       |
|      velero       |     snapshot-controller      |                [piraeus-charts/snapshot-controller](https://artifacthub.io/packages/helm/piraeus-charts/snapshot-controller)                |     5.1.1     |     5.1.1      |  2026-06-15   |  ✅   |           |       |
|  home-assistant   |        home-assistant        |                          [helm-hass/home-assistant](https://artifacthub.io/packages/helm/helm-hass/home-assistant)                          |    0.3.69     |     0.3.69     |  2026-07-04   |  ✅   |           |       |
|  home-assistant   |             emqx             |                                [emqx-operator/emqx](https://artifacthub.io/packages/helm/emqx-operator/emqx)                                |     5.8.9     |     5.8.9      |  2025-12-31   |  ✅   |           |       |
|      default      |         echo-server          |                                [ealenn/echo-server](https://artifacthub.io/packages/helm/ealenn/echo-server)                                |     0.5.0     |     0.5.0      |  2022-07-17   |  ✅   |           |       |
|      metallb      |           metallb            |                                   [metallb/metallb](https://artifacthub.io/packages/helm/metallb/metallb)                                   |    0.16.1     |     0.16.1     |  2026-05-27   |  ✅   |           |       |
| monitoring-system | prometheus-blackbox-exporter | [prometheus-community/prometheus-blackbox-exporter](https://artifacthub.io/packages/helm/prometheus-community/prometheus-blackbox-exporter) |    11.15.1    |    11.15.1     |  2026-06-30   |  ✅   |           |       |
|      metallb      |           podinfo            |                                   [podinfo/podinfo](https://artifacthub.io/packages/helm/podinfo/podinfo)                                   |    6.14.0     |     6.14.0     |  2026-06-18   |  ✅   |           |       |
|  longhorn-system  |           longhorn           |                                 [longhorn/longhorn](https://artifacthub.io/packages/helm/longhorn/longhorn)                                 |    1.12.0     |     1.12.0     |  2026-06-02   |  ✅   |           |       |
|  traefik-system   |      cert-manager-crds       |                        [wiremind/cert-manager-crds](https://artifacthub.io/packages/helm/wiremind/cert-manager-crds)                        |    1.20.0     |     1.20.0     |  2026-03-16   |  ✅   |           |       |
| monitoring-system |        helm-exporter         |                           [sstarcher/helm-exporter](https://artifacthub.io/packages/helm/sstarcher/helm-exporter)                           | 1.3.0+109c2ba | 1.3.0+109c2ba  |  2025-11-27   |  ✅   |           |       |
|      velero       |            velero            |                               [vmware-tanzu/velero](https://artifacthub.io/packages/helm/vmware-tanzu/velero)                               |    12.1.0     |     12.1.0     |  2026-06-25   |  ✅   |           |       |
|  traefik-system   |           homepage           |                       [m0nsterrr-homepage/homepage](https://artifacthub.io/packages/helm/m0nsterrr-homepage/homepage)                       |    4.13.0     |     4.13.0     |  2026-06-15   |  ✅   |           |       |
