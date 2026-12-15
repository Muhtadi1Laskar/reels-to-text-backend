package model

import "time"

type JobModel struct {
	JobID            string    `json:"job_id" db:"job_id"`
	ReelURL          string    `json:"reel_url" db:"reel_url"`
	Status           *string    `json:"status" db:"status"`
	ErrorMessage     *string    `json:"error_message" db:"error_message"`
	CreatedAt        *time.Time `json:"created_at" db:"created_at"`
	CompletedAt      *time.Time `json:"completed_at" db:"completed_at"`
	GithubWorkflowID int64     `json:"github_run_id" db:"github_run_id"`
}

type JobResponse struct {
	Message          string `json:"message"`
	JobID            string `json:"jobID"`
	Status           string `json:"status"`
	GithubWorkflowID int64  `json:"githubWorkflowID"`
}

type WorkFlowDispatchResponse struct {
	WorkflowRunID int64  `json:"workflow_run_id"`
	RunURL        string `json:"run_url"`
	HTMLURL       string `json:"html_url"`
}

type JobRequestModel struct {
	URL string `json:"url" validate:"required"`
}

type WorkFlowRunStatus struct {
	ID         int64   `json:"id"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
	HTMLURL    string  `json:"html_url"`
}

type JobStatusRequestModel struct {
	JobID string `json:"JobID"`
}
