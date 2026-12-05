package service

const smartProtocolSessionKey = "openai_smart_protocol_session"

type openAISmartProtocolDecision struct {
	Mode            string `json:"mode"`
	Protocol        string `json:"protocol"`
	Candidate       string `json:"candidate"`
	Reason          string `json:"reason"`
	Source          string `json:"prediction_source"`
	PredictedOutput int    `json:"predicted_output,omitempty"`
	Samples         int    `json:"samples"`
}

type openAISmartProtocolSession struct {
	Decision     openAISmartProtocolDecision
	AccountID    int64
	ConnectionID string
	Revision     int64
	// LastResponse is owned by this downstream connection, never a global ID cache.
	LastResponse string
}
