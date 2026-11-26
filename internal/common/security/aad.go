package security

// 凭据密文的历史 AAD。这些字符串属于密文格式的一部分：
// 改动任意一个都会让已加密的凭据无法解密，只能原样引用。
const (
	AADModelCredential   = "omnidesk-ai/model-credential/v1"
	AADChannelCredential = "omnidesk-ai/channel-credential/v1"
	AADMarketingProvider = "omnidesk-ai/marketing-provider/v1"
)
