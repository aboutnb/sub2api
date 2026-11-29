package service

import "context"

func accountSupportsOpenAICapabilitiesForRequest(ctx context.Context, account *Account, requestedModel string, requiredCapability OpenAIEndpointCapability, requiredImageCapability OpenAIImagesCapability) bool {
	if account == nil || openAIImageRequestRejection(ctx, account, requestedModel) != "" {
		return false
	}
	if !account.HasManagedOpenAIConnections() && requiredImageCapability == "" && account.IsExcelBPSEnabledForModel(requestedModel) {
		switch requiredCapability {
		case OpenAIEndpointCapabilityChatCompletions, OpenAIEndpointCapabilityResponses, OpenAIEndpointCapabilityResponsesCompact:
			return true
		}
	}
	return account.supportsOpenAIEndpointCapabilityForRequest(ctx, requiredCapability) && account.SupportsOpenAIImageCapability(requiredImageCapability)
}
