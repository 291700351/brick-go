package xjwt

// Config yaml 文件配置 JWT
type Config struct {
	Secret string
	Expire int64
	Issuer string
	Prefix string
}
