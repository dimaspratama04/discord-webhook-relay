package relay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
)

type AlertPayload struct {
	Incident struct {
		Summary                 string `json:"summary"`
		State                   string `json:"state"`
		URL                     string `json:"url"`
		ObservedValue           string `json:"observed_value"`
		ThresholdValue          string `json:"threshold_value"`
		PolicyName              string `json:"policy_name"`
		ResourceDisplayName     string `json:"resource_display_name"`
		ResourceTypeDisplayName string `json:"resource_type_display_name"`
		Resource                struct {
			Labels struct {
				ProjectID  string `json:"project_id"`
				DatabaseID string `json:"database_id"`
				Region     string `json:"region"`
			} `json:"labels"`
		} `json:"resource"`
	} `json:"incident"`
}

type DiscordMessage struct {
	Content string `json:"content"`
}

func WebhookRelay(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		log.Println("ERROR: invalid HTTP method:", r.Method)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		log.Println("ERROR: failed to read body:", err)
		return
	}

	// log.Println("INFO: incoming payload:", string(body))

	var payload AlertPayload
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		log.Println("ERROR: failed to unmarshal payload:", err)
		return
	}

	policyName := payload.Incident.PolicyName
	service := payload.Incident.ResourceTypeDisplayName
	instance := payload.Incident.ResourceDisplayName
	projectID := payload.Incident.Resource.Labels.ProjectID

	strToFloatCurrentValue, _ := strconv.ParseFloat(payload.Incident.ObservedValue, 64)
	strToFloatThreshold, _ := strconv.ParseFloat(payload.Incident.ThresholdValue, 64)
	percentValue := strToFloatCurrentValue * 100
	percentThreshold := strToFloatThreshold * 100

	if projectID == "" || instance == "" {
		http.Error(w, "missing resource labels", http.StatusBadRequest)
		log.Println("ERROR: project_id or database_id missing")
		return
	}

	var message string

	if payload.Incident.State == "open" {
		message = fmt.Sprintf(`
🚨 %s
[ALERT]
%s (%s)
%.2f%% (%.2f%% threshold) 
ref: %s`,
			service,
			instance,
			projectID,
			percentValue,
			percentThreshold,
			policyName,
		)
	} else {
		message = fmt.Sprintf(`
✅ %s
[RESOLVED]	
%s (%s)
%.2f%% (%.2f%% threshold) 
ref: %s`,
			service,
			instance,
			projectID,
			percentValue,
			percentThreshold,
			policyName,
		)
	}

	discordPayload := DiscordMessage{
		Content: message,
	}

	jsonBody, err := json.Marshal(discordPayload)
	if err != nil {
		http.Error(w, "failed to encode discord payload", http.StatusInternalServerError)
		log.Println("ERROR: failed to marshal discord payload:", err)
		return
	}

	webhookURL := os.Getenv("BASE_URL_DISCORD")
	webhookToken := os.Getenv("WEBHOOK_TOKEN")

	if webhookURL == "" || webhookToken == "" {
		http.Error(w, "discord webhook env not set", http.StatusInternalServerError)
		log.Println("ERROR: missing discord webhook env")
		return
	}

	fullWebhook := fmt.Sprintf("%s/%s", webhookURL, webhookToken)

	resp, err := http.Post(
		fullWebhook,
		"application/json",
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		http.Error(w, "failed to send discord webhook", http.StatusBadGateway)
		log.Println("ERROR: discord request failed:", err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		http.Error(w, "discord returned error, please check your environment variables.", http.StatusBadGateway)
		log.Println("ERROR: discord response:", resp.StatusCode, string(respBody))
		return
	}

	log.Println("INFO: alert successfully sent to discord")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
