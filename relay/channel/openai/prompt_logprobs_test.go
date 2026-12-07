package openai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestConvertOpenAIRequestPromptLogprobs(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("preserved for compatible model", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		info := &relaycommon.RelayInfo{
			ChannelMeta:     &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeOpenAI, UpstreamModelName: "vllm-qwen"},
			OriginModelName: "vllm-qwen",
		}
		req := &dto.GeneralOpenAIRequest{
			Model:          "vllm-qwen",
			PromptLogprobs: json.RawMessage("1"),
		}
		out, err := (&Adaptor{}).ConvertOpenAIRequest(c, info, req)
		require.NoError(t, err)
		converted, ok := out.(*dto.GeneralOpenAIRequest)
		require.True(t, ok)
		require.Equal(t, json.RawMessage("1"), converted.PromptLogprobs)
	})

	t.Run("cleared when model disables logprobs", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		info := &relaycommon.RelayInfo{
			ChannelMeta:     &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeOpenAI, UpstreamModelName: "gpt-6-astra"},
			OriginModelName: "gpt-6-astra",
		}
		req := &dto.GeneralOpenAIRequest{
			Model:          "gpt-6-astra",
			PromptLogprobs: json.RawMessage("1"),
		}
		out, err := (&Adaptor{}).ConvertOpenAIRequest(c, info, req)
		require.NoError(t, err)
		converted, ok := out.(*dto.GeneralOpenAIRequest)
		require.True(t, ok)
		require.Nil(t, converted.PromptLogprobs)
	})
}
