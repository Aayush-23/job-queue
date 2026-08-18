package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type createJobRequest struct {
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	RunAt       *time.Time      `json:"run_at,omitempty"`
	MaxAttempts *int            `json:"max_attempts,omitempty"`
}

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "job-queue server URL")
	jobType := flag.String("type", "random", "job type (print, send_email, or random)")
	payload := flag.String("payload", "", "JSON payload (defaults based on job type)")
	to := flag.String("to", "test@example.com", "email recipient for send_email")
	subject := flag.String("subject", "hello from push", "email subject for send_email")
	body := flag.String("body", "this is a test email", "email body for send_email")
	n := flag.Int("n", 1, "number of jobs to enqueue")
	delay := flag.Duration("delay", 0, "schedule jobs this far in the future (e.g. 5s, 1m)")
	maxAttempts := flag.Int("max-attempts", 0, "override max attempts (0 = server default)")
	wait := flag.Bool("wait", false, "poll each job until it leaves PENDING/RUNNING")
	timeout := flag.Duration("timeout", 30*time.Second, "how long -wait polls before giving up")
	flag.Parse()

	client := &http.Client{Timeout: 10 * time.Second}

	for i := 1; i <= *n; i++ {
		chosenType := *jobType
		if chosenType == "" || chosenType == "random" {
			chosenType = randomJobType()
		}

		payloadJSON, err := resolvePayload(chosenType, *payload, *to, *subject, *body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "job %d: %v\n", i, err)
			os.Exit(1)
		}

		req := createJobRequest{
			Type:    chosenType,
			Payload: json.RawMessage(payloadJSON),
		}
		if *delay > 0 {
			runAt := time.Now().Add(*delay)
			req.RunAt = &runAt
		}
		if *maxAttempts > 0 {
			req.MaxAttempts = maxAttempts
		}

		job, err := createJob(client, *baseURL, req)
		if err != nil {
			fmt.Fprintf(os.Stderr, "job %d: %v\n", i, err)
			os.Exit(1)
		}

		fmt.Printf("enqueued %s type=%s status=%s\n", job["id"], job["type"], job["status"])

		if *wait {
			id, _ := job["id"].(string)
			final, err := waitForJob(client, *baseURL, id, *timeout)
			if err != nil {
				fmt.Fprintf(os.Stderr, "job %s: %v\n", id, err)
				os.Exit(1)
			}
			fmt.Printf("  -> status=%s attempts=%v\n", final["status"], final["attempts"])
		}
	}
}

func randomJobType() string {
	types := []string{"print", "send_email"}
	return types[rand.Intn(len(types))]
}

func resolvePayload(jobType, payload, to, subject, body string) (string, error) {
	if payload != "" {
		if !json.Valid([]byte(payload)) {
			return "", fmt.Errorf("payload is not valid JSON: %s", payload)
		}
		return payload, nil
	}

	switch jobType {
	case "print":
		b, err := json.Marshal(map[string]string{"message": "hello from push"})
		if err != nil {
			return "", err
		}
		return string(b), nil
	case "send_email":
		b, err := json.Marshal(map[string]string{
			"to":      to,
			"subject": subject,
			"body":    body,
		})
		if err != nil {
			return "", err
		}
		return string(b), nil
	default:
		return "", fmt.Errorf("unknown job type %q (expected print, send_email, or random)", jobType)
	}
}

func createJob(client *http.Client, baseURL string, req createJobRequest) (map[string]any, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := client.Post(baseURL+"/jobs", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("POST /jobs: %w", err)
	}
	defer resp.Body.Close()

	return decodeJob(resp)
}

func waitForJob(client *http.Client, baseURL, id string, timeout time.Duration) (map[string]any, error) {
	deadline := time.Now().Add(timeout)
	for {
		job, err := getJob(client, baseURL, id)
		if err != nil {
			return nil, err
		}

		status, _ := job["status"].(string)
		if status != "PENDING" && status != "RUNNING" {
			return job, nil
		}
		if time.Now().After(deadline) {
			return job, fmt.Errorf("timed out waiting (status=%s)", status)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func getJob(client *http.Client, baseURL, id string) (map[string]any, error) {
	resp, err := client.Get(baseURL + "/jobs/" + id)
	if err != nil {
		return nil, fmt.Errorf("GET /jobs/%s: %w", id, err)
	}
	defer resp.Body.Close()

	return decodeJob(resp)
}

func decodeJob(resp *http.Response) (map[string]any, error) {
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(raw))
	}

	var job map[string]any
	if err := json.Unmarshal(raw, &job); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return job, nil
}
