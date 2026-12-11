package service

func AdaptOpenAIForwardResult(src *OpenAIForwardResult) *ForwardResult {
	if src == nil {
		return nil
	}
	return &ForwardResult{
		RequestID:        src.RequestID,
		UsageUnavailable: src.UsageUnavailable,
		UpstreamHeaders:  src.UpstreamHeaders,
		Usage: ClaudeUsage{
			InputTokens:              src.Usage.InputTokens,
			OutputTokens:             src.Usage.OutputTokens,
			CacheCreationInputTokens: src.Usage.CacheCreationInputTokens,
			CacheReadInputTokens:     src.Usage.CacheReadInputTokens,
			ImageOutputTokens:        src.Usage.ImageOutputTokens,
		},
		Model:                         src.Model,
		UpstreamModel:                 src.UpstreamModel,
		UpstreamResponseModel:         src.UpstreamResponseModel,
		UpstreamResponseModelConflict: src.UpstreamResponseModelConflict,
		UpstreamResponseServiceTier:   src.UpstreamResponseServiceTier,
		Stream:                        src.Stream,
		Duration:                      src.Duration,
		FirstTokenMs:                  src.FirstTokenMs,
		ClientDisconnect:              src.ClientDisconnect,
		ReasoningEffort:               src.ReasoningEffort,
		RequestedReasoningEffort:      src.RequestedReasoningEffort,
		ServiceTier:                   src.ServiceTier,
		SearchCount:                   src.SearchCount,
		AudioUsage:                    src.AudioUsage,
	}
}
