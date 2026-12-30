# Scraping Special Backends

## PgBouncer

Given that PgBouncer is a connection pooler, it doesn't support all the commands that a regular SQL database does, so
we need to make some adjustments to the configuration:

- add `enable_ping: false` to the target or job configuration as PgBouncer doesn't support the ping command;
- add `no_prepared_statement: true` to the metric or query configuration as PgBouncer doesn't support the extended query
  protocol;

For pgx (default from `v0.25.0`) driver, we also need to add `default_query_exec_mode=simple_protocol` parameter to the DSN
(for v5).

Below is an example of a metric configuration for PgBouncer:

```yaml
metrics:
  - metric_name: max_connections
    no_prepared_statement: true
    type: gauge
    help: "Maximum number of allowed server connections for the database."
    values: [max_connections]
    key_labels:
      - name
      - database
      - force_user
      - pool_mode
      - disabled
      - paused
      - current_connections
      - reserve_pool
      - min_pool_size
      - pool_size
      - port
    query: |
      SHOW DATABASES;
```

## ProxySQL, Clickhouse

Same goes for ProxySQL and Clickhouse, where we need to add `no_prepared_statement: true` to the metric or query
configuration, as these databases do not support prepared statements.

## Snowflake

In case, you connect to a data warehouse (e.g. Snowflake) you don't want to keep online all the time (due to the extra
cost), you might want to disable `ping` by setting `enable_ping: false`.

Since `v0.25.0`, the Snowflake driver is only included in the `-extra` container image, so make sure to use the
respective tag (e.g. `0.25.1-extra`). The Helm chart uses the default image unless `image.tag` is set.

Snowflake returns unquoted identifiers in upper case, while `sql_exporter` matches column names case-sensitively. Quote
the column aliases, otherwise the query fails with `Missing values for the requested columns`:

```yaml
metrics:
  - metric_name: snowflake_warehouse_credits_used
    type: gauge
    help: "Credits used per warehouse for the last 24 hours."
    key_labels: [warehouse_name]
    values: [credits_used]
    query: |
      SELECT WAREHOUSE_NAME AS "warehouse_name", SUM(CREDITS_USED) AS "credits_used"
      FROM SNOWFLAKE.ACCOUNT_USAGE.WAREHOUSE_METERING_HISTORY
      WHERE START_TIME >= DATEADD(hour, -24, CURRENT_TIMESTAMP())
      GROUP BY WAREHOUSE_NAME
```

If queries run rarely (e.g. `min_interval: 6h`), the session may expire while the connection stays idle in the pool, and
the next queries fail with `390114: Authentication token has expired`. Set `max_connection_lifetime` in the `global`
section to a value shorter than the [session idle timeout](https://docs.snowflake.com/en/user-guide/session-policies)
(four hours by default), so that an old connection is replaced with a new one:

```yaml
global:
  max_connection_lifetime: 1h
```

For key-pair authentication, pass the private key in the connection string:

```text
snowflake://user@org-account/db/schema?warehouse=wh&role=role&authenticator=snowflake_jwt&privateKey=${PRIVATE_KEY}
```

The driver expects an unencrypted PKCS#8 key in DER format, encoded as URL-safe base64 with the padding (`=`) preserved:

```sh
openssl pkcs8 -topk8 -nocrypt -in rsa_key.pem -outform der | openssl base64 -A | tr '+/' '-_'
```
