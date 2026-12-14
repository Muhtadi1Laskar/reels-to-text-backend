package service

import (
	"context"
	"fmt"
	"reels-to-text/internal/model"
	"reels-to-text/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateJobService(
	ctx context.Context,
	pool *pgxpool.Pool,
	reelURL string,
) (
	model.JobResponse,
	error,
) {
	job, err := repository.CreateJob(
		ctx,
		pool,
		reelURL,
	)
	if err != nil {
		return model.JobResponse{}, err
	}

	githubRunID, err := TriggerWorkFlow(
		ctx,
		reelURL,
		job.JobID,
	)

	if err != nil {
		errorMessage := "Workflow dispatch failed"
		updateErr := repository.UpdateJobStatus(
			ctx,
			pool,
			job.JobID,
			"failed",
			&errorMessage,
		)

		if updateErr != nil {
			return model.JobResponse{}, fmt.Errorf(
				"workflow dispatch failed: %w; additionally, failed to update job: %v",
				err,
				updateErr,
			)
		}
		return model.JobResponse{}, err
	}

	err = repository.UpdateGithubID(
		ctx,
		pool,
		githubRunID,
		job.JobID,
	)
	if err != nil {
		return model.JobResponse{}, fmt.Errorf(
			"workflow was dispatched successfully (run ID: %d), but failed to save its ID: %w",
			githubRunID,
			err,
		)
	}

	response := model.JobResponse{
		Message:          "Processing job successfully",
		JobID:            job.JobID,
		Status:           "pending",
		GithubWorkflowID: githubRunID,
	}

	return response, nil
}

func CheckJobStatusService(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobID string,
) (
	model.JobModel,
	error,
) {
	var job model.JobModel

	job, err := repository.GetJobByID(
		ctx,
		pool,
		jobID,
	)
	if err != nil {
		return model.JobModel{}, err
	}

	status := job.Status
	if *status == "completed" || *status == "failed" {
		return job, nil
	}

	jobStatus := SyncJobStatus(
		ctx,
		pool,
		job,
	)

	if jobStatus != nil {
		return model.JobModel{}, jobStatus
	}

	job, err = repository.GetJobByID(
		ctx,
		pool,
		jobID,
	)
	if err != nil {
		return model.JobModel{}, err
	}

	return  job, nil
}

func SyncJobStatus (
	ctx context.Context,
	pool *pgxpool.Pool,
	job model.JobModel,
) error {
	run, err := GetWorkflowRunStatus(ctx, job.GithubWorkflowID)
	if err != nil {
		return  err
	}

	switch run.Status {
	case "queued":
		return nil
	
	case "in_progress":
		return repository.UpdateJobStatus(
			ctx, pool, job.JobID, "processing", nil,
		)
	case "completed":
		if run.Conclusion == nil {
			return nil
		}

		if *run.Conclusion == "success" {
			return repository.UpdateJobStatus(
				ctx, pool, job.JobID, "completed", nil,
			)
		}

		message := "Github workflow ended: " +  *run.Conclusion

		return repository.UpdateJobStatus(
			ctx, pool, job.JobID, "failed", &message,
		)
	}

	return nil
}

