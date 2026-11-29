Name: {{.serviceName}}.rpc
ListenOn: 0.0.0.0:8080
Mode: dev

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: {{.serviceName}}.rpc

# Dsn 留空则不连库。字段含义与 api 模板的 DB 段一致。
DB:
  Dsn: ""
  MaxOpenConns: 100
  MaxIdleConns: 20
  ConnMaxLifetime: 3600
  LogLevel: info
  SlowThresholdMs: 200
