Name: {{.serviceName}}
Host: {{.host}}
Port: {{.port}}

# 库名与 service 同名不合法（带连字符），上线前改成实际库名。
# 值为空时 xgorm.MustNew 会直接报错，逼你在部署前把连接补上。
DB:
  Dsn: "root:CHANGE_ME@tcp(127.0.0.1:3306)/brick?charset=utf8mb4&parseTime=True&loc=Local"
  MaxOpenConns: 100
  MaxIdleConns: 20
  ConnMaxLifetime: 3600
  LogLevel: info
  SlowThresholdMs: 200
