package service


import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reels-to-text/internal/model"
	"time"
)


func TriggerWorkFlow(
	ctx context.Context,
	reelURL string,
	jobID string,
) (
	int64,
	error,
) {
	token := os.Getenv("GITHUB_TOKEN")
	owner := os.Getenv("GITHUB_OWNER")
	repo := os.Getenv("GITHUB_REPO")

	if token == "" || owner == "" || repo == "" {
		return 0, fmt.Errorf("missing Github configuration")
	}

	url := fmt.Sprintf(
		"https://api.github.com/repos/%s/%s/actions/workflows/process-reel.yml/dispatches",
		owner,
		repo,
	)

	payload := map[string]interface{}{
		"ref": "main",
		"inputs": map[string]string{
			"reel_url": reelURL,
			"job_id":    jobID,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create GitHub request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("GITHUB_TOKEN"))
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)

		return 0, fmt.Errorf(
			"workflow dispatch failed: %s - %s",
			resp.Status,
			string(body),
		)
	}

	var result model.WorkFlowDispatchResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode GitHub response: %w", err)
	}

	return result.WorkflowRunID, nil
}

func GetWorkflowRunStatus (
	ctx context.Context,
	runID int64,
) (
	model.WorkFlowRunStatus,
	error,
) {
	var result model.WorkFlowRunStatus

	github_owner := os.Getenv("GITHUB_OWNER")
	github_repo := os.Getenv("GITHUB_REPO")

	url := fmt.Sprintf(
		"https://api.github.com/repos/%s/%s/actions/runs/%d",
		github_owner,
		github_repo,
		runID,
	)

	req, err := http.NewRequestWithContext(
		ctx, 
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return result, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
    req.Header.Set("Authorization", "Bearer "+os.Getenv("GITHUB_TOKEN"))
    req.Header.Set("X-GitHub-Api-Version", "2026-03-10")

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return result, fmt.Errorf(
			"github API error: %s - %s",
			resp.Status,
			string(body),
		)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, nil
	}

	return result, nil
}
