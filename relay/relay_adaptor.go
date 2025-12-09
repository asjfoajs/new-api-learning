package relay

import (
	"github.com/asjfoajs/new-api-learning/constant"
	"github.com/asjfoajs/new-api-learning/relay/channel"
	"github.com/asjfoajs/new-api-learning/relay/channel/ali"
	"github.com/asjfoajs/new-api-learning/relay/channel/aws"
	"github.com/asjfoajs/new-api-learning/relay/channel/baidu"
	"github.com/asjfoajs/new-api-learning/relay/channel/baidu_v2"
	"github.com/asjfoajs/new-api-learning/relay/channel/claude"
	"github.com/asjfoajs/new-api-learning/relay/channel/cloudflare"
	"github.com/asjfoajs/new-api-learning/relay/channel/cohere"
	"github.com/asjfoajs/new-api-learning/relay/channel/coze"
	"github.com/asjfoajs/new-api-learning/relay/channel/deepseek"
	"github.com/asjfoajs/new-api-learning/relay/channel/dify"
	"github.com/asjfoajs/new-api-learning/relay/channel/gemini"
	"github.com/asjfoajs/new-api-learning/relay/channel/jimeng"
	"github.com/asjfoajs/new-api-learning/relay/channel/jina"
	"github.com/asjfoajs/new-api-learning/relay/channel/minimax"
	"github.com/asjfoajs/new-api-learning/relay/channel/mistral"
	"github.com/asjfoajs/new-api-learning/relay/channel/mokaai"
	"github.com/asjfoajs/new-api-learning/relay/channel/moonshot"
	"github.com/asjfoajs/new-api-learning/relay/channel/ollama"
	"github.com/asjfoajs/new-api-learning/relay/channel/openai"
	"github.com/asjfoajs/new-api-learning/relay/channel/palm"
	"github.com/asjfoajs/new-api-learning/relay/channel/perplexity"
	"github.com/asjfoajs/new-api-learning/relay/channel/replicate"
	"github.com/asjfoajs/new-api-learning/relay/channel/siliconflow"
	"github.com/asjfoajs/new-api-learning/relay/channel/submodel"
	"github.com/asjfoajs/new-api-learning/relay/channel/tencent"
	"github.com/asjfoajs/new-api-learning/relay/channel/vertex"
	"github.com/asjfoajs/new-api-learning/relay/channel/volcengine"
	"github.com/asjfoajs/new-api-learning/relay/channel/xai"
	"github.com/asjfoajs/new-api-learning/relay/channel/xunfei"
	"github.com/asjfoajs/new-api-learning/relay/channel/zhipu"
	"github.com/asjfoajs/new-api-learning/relay/channel/zhipu_4v"
)

func GetAdaptor(apiType int) channel.Adaptor {
	switch apiType {
	case constant.APITypeAli:
		return &ali.Adaptor{}
	case constant.APITypeAnthropic:
		return &claude.Adaptor{}
	case constant.APITypeBaidu:
		return &baidu.Adaptor{}
	case constant.APITypeGemini:
		return &gemini.Adaptor{}
	case constant.APITypeOpenAI:
		return &openai.Adaptor{}
	case constant.APITypePaLM:
		return &palm.Adaptor{}
	case constant.APITypeTencent:
		return &tencent.Adaptor{}
	case constant.APITypeXunfei:
		return &xunfei.Adaptor{}
	case constant.APITypeZhipu:
		return &zhipu.Adaptor{}
	case constant.APITypeZhipuV4:
		return &zhipu_4v.Adaptor{}
	case constant.APITypeOllama:
		return &ollama.Adaptor{}
	case constant.APITypePerplexity:
		return &perplexity.Adaptor{}
	case constant.APITypeAws:
		return &aws.Adaptor{}
	case constant.APITypeCohere:
		return &cohere.Adaptor{}
	case constant.APITypeDify:
		return &dify.Adaptor{}
	case constant.APITypeJina:
		return &jina.Adaptor{}
	case constant.APITypeCloudflare:
		return &cloudflare.Adaptor{}
	case constant.APITypeSiliconFlow:
		return &siliconflow.Adaptor{}
	case constant.APITypeVertexAi:
		return &vertex.Adaptor{}
	case constant.APITypeMistral:
		return &mistral.Adaptor{}
	case constant.APITypeDeepSeek:
		return &deepseek.Adaptor{}
	case constant.APITypeMokaAI:
		return &mokaai.Adaptor{}
	case constant.APITypeVolcEngine:
		return &volcengine.Adaptor{}
	case constant.APITypeBaiduV2:
		return &baidu_v2.Adaptor{}
	case constant.APITypeOpenRouter:
		return &openai.Adaptor{}
	case constant.APITypeXinference:
		return &openai.Adaptor{}
	case constant.APITypeXai:
		return &xai.Adaptor{}
	case constant.APITypeCoze:
		return &coze.Adaptor{}
	case constant.APITypeJimeng:
		return &jimeng.Adaptor{}
	case constant.APITypeMoonshot:
		return &moonshot.Adaptor{} // Moonshot uses Claude API
	case constant.APITypeSubmodel:
		return &submodel.Adaptor{}
	case constant.APITypeMiniMax:
		return &minimax.Adaptor{}
	case constant.APITypeReplicate:
		return &replicate.Adaptor{}
	}
	return nil
}
