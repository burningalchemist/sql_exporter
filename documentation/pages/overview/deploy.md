# Deployment

SQL Exporter can be deployed in a variety of ways, depending on your environment and preferences. Below are some common
deployment methods:

- Download a prebuilt binary for your operating system and architecture. You can find the latest releases on the
  [GitHub releases page](https://github.com/burningalchemist/sql_exporter/releases/latest);

- Download a prebuilt package for your operating system. SQL Exporter is available as a package for Debian and
  Fedora-based distributions (for `linux/amd64`). You can find the latest releases on the [GitHub releases
  page](https://github.com/burningalchemist/sql_exporter/releases/latest);

- Pull a container image. SQL Exporter is available as a Docker image on [Docker
  Hub](https://hub.docker.com/r/burningalchemist/sql_exporter);

- Use a Helm chart. More information about the Helm chart can be found in the chart
[README](https://github.com/burningalchemist/sql_exporter/blob/master/helm/README.md), and also at
[ArtifactHub](https://artifacthub.io/packages/helm/sql-exporter/sql-exporter). The Helm chart also comes with
provenance files to verify the authenticity of the chart and its contents.

## Build from source

Prerequisites:

- Go Compiler
- GNU Make

By default we produce a binary with all the supported drivers with the following command:

```sh
make build
```

## Deployment patterns

### Sidecar

SQL Exporter may be deployed alongside the DB server it collects metrics from. If both the exporter and the DB server
are on the same host, they will share the same failure domain: they will usually be either both up and running or both
down.

When the database is unreachable, `/metrics` responds with HTTP code `500 Internal Server Error`, causing Prometheus to
record `up=0` for that scrape. Only metrics defined by collectors are exported on the `/metrics` endpoint.

### Shared service

Another way to deploy SQL Exporter is as a shared service, which collects metrics from multiple database servers. In
this case, SQL Exporter is deployed as a separate service, and it connects to multiple database servers to collect
metrics.

This pattern allows for centralized monitoring of multiple databases, but it also introduces a single point of
failure: if the SQL Exporter service goes down, metrics collection from all databases will be affected. So, it is
important to ensure high availability and proper monitoring of the SQL Exporter service itself.

SQL Exporter own process metrics are exported at `/sql_exporter_metrics`, that might come in handy to monitor the
health of the exporter itself.
