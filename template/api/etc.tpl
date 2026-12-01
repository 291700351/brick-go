Name: {{.serviceName}}
Host: {{.host}}
Port: {{.port}}

# token 由 pkg/xjwt 签发、pkg/xhttp.JWTAuth 校验；AccessSecret 上线前换成随机串。
JwtAuth:
  AccessSecret: "CHANGE_ME_jwt_secret"
  AccessExpire: 86400

# 只是转发 rpc、不碰库的服务：整段 DB 可以不配，xdao 是懒连接，启动不会连库。
# 真要用 DAO 而 Dsn 为空时，第一次查询会直接报错，逼你在部署前把连接补上。
DB:
  # mysql / postgres / sqlite / sqlserver；换库只改这两行，上层代码不动
  Driver: mysql
  Dsn: "root:CHANGE_ME@tcp(127.0.0.1:3306)/brick?charset=utf8mb4&parseTime=True&loc=Local"
  MaxOpenConns: 100
  MaxIdleConns: 20
  ConnMaxLifetime: 3600
  LogLevel: info
  SlowThresholdMs: 200
