package service

const openAI400HistoryDiagnosticKey = "openai_400_history_diagnostic"

type OpenAI400HistoryDiagnostic struct {
	Applied  bool   `json:"applied"`
	After409 bool   `json:"after_409"`
	Decision string `json:"decision"`
}
