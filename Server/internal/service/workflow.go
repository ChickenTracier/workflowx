package service

import (
	"errors"
	"fmt"

	"wf-server/internal/dto"
	"wf-server/internal/model"
	"wf-server/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrWorkflowNotFound = errors.New("workflow not found")
	ErrNotOwner         = errors.New("not the owner")
)

type WorkflowService struct {
	workflowRepo   *repository.WorkflowRepo
	modelRefRepo   *repository.ModelRefRepo
	likeRepo       *repository.LikeRepo
	starRepo       *repository.StarRepo
	commentRepo    *repository.CommentRepo
	civitaiService *CivitaiService
}

func NewWorkflowService(
	workflowRepo *repository.WorkflowRepo,
	modelRefRepo *repository.ModelRefRepo,
	likeRepo *repository.LikeRepo,
	starRepo *repository.StarRepo,
	commentRepo *repository.CommentRepo,
	civitaiService *CivitaiService,
) *WorkflowService {
	return &WorkflowService{
		workflowRepo:   workflowRepo,
		modelRefRepo:   modelRefRepo,
		likeRepo:       likeRepo,
		starRepo:       starRepo,
		commentRepo:    commentRepo,
		civitaiService: civitaiService,
	}
}

func (s *WorkflowService) Create(userID uint, title, description, workflowJSON, coverURL, category, tags string, isPublic bool, modelRefs []dto.CreateModelRefRequest) (*model.Workflow, error) {
	for i := range modelRefs {
		r := &modelRefs[i]
		if r.CivitaiModelID <= 0 || r.CivitaiVersionID <= 0 || r.CivitaiFileID <= 0 {
			return nil, fmt.Errorf("%w: incomplete model artifact identity", ErrInvalidCivitaiArtifact)
		}
		manifest, err := s.civitaiService.GetArtifactManifest(r.CivitaiModelID, r.CivitaiVersionID, r.CivitaiFileID)
		if err != nil {
			return nil, err
		}
		r.FileName = manifest.OriginalName
		r.FolderKey = manifest.FolderKey
		r.SHA256 = manifest.SHA256
		r.ExpectedSizeBytes = manifest.SizeBytes
	}

	w := &model.Workflow{
		UserID:       userID,
		Title:        title,
		Description:  description,
		WorkflowJSON: workflowJSON,
		CoverURL:     coverURL,
		Category:     category,
		Tags:         tags,
		IsPublic:     isPublic,
	}
	if err := s.workflowRepo.Create(w); err != nil {
		return nil, err
	}

	if len(modelRefs) > 0 {
		refs := make([]model.ModelRef, len(modelRefs))
		for i, r := range modelRefs {
			refs[i] = model.ModelRef{
				WorkflowID:        w.ID,
				ModelName:         r.ModelName,
				ModelType:         r.ModelType,
				NodeID:            r.NodeID,
				CivitaiModelID:    r.CivitaiModelID,
				CivitaiVersionID:  r.CivitaiVersionID,
				CivitaiFileID:     r.CivitaiFileID,
				FileName:          r.FileName,
				WorkflowModelPath: r.WorkflowModelPath,
				FolderKey:         r.FolderKey,
				SHA256:            r.SHA256,
				ExpectedSizeBytes: r.ExpectedSizeBytes,
				DownloadURL:       r.DownloadURL,
				PreviewURL:        r.PreviewURL,
			}
		}
		if err := s.modelRefRepo.BatchCreate(refs); err != nil {
			return nil, err
		}
	} else if workflowJSON != "" {
		refs := s.extractModelRefs(w.ID, workflowJSON)
		if err := s.modelRefRepo.BatchCreate(refs); err != nil {
			return nil, err
		}
	}

	return w, nil
}

func (s *WorkflowService) GetByID(id uint) (*model.Workflow, []model.ModelRef, error) {
	w, err := s.workflowRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrWorkflowNotFound
		}
		return nil, nil, err
	}
	refs, err := s.modelRefRepo.ListByWorkflow(id)
	if err != nil {
		return nil, nil, err
	}
	return w, refs, nil
}

func (s *WorkflowService) Update(userID uint, workflowID uint, title, description, workflowJSON, coverURL, category, tags *string, isPublic *bool) (*model.Workflow, error) {
	w, err := s.workflowRepo.FindByID(workflowID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowNotFound
		}
		return nil, err
	}
	if w.UserID != userID {
		return nil, ErrNotOwner
	}

	if title != nil {
		w.Title = *title
	}
	if description != nil {
		w.Description = *description
	}
	if workflowJSON != nil {
		w.WorkflowJSON = *workflowJSON
	}
	if coverURL != nil {
		w.CoverURL = *coverURL
	}
	if category != nil {
		w.Category = *category
	}
	if tags != nil {
		w.Tags = *tags
	}
	if isPublic != nil {
		w.IsPublic = *isPublic
	}

	if err := s.workflowRepo.Update(w); err != nil {
		return nil, err
	}

	if workflowJSON != nil && *workflowJSON != "" {
		if err := s.modelRefRepo.DeleteByWorkflow(workflowID); err != nil {
			return nil, err
		}
		refs := s.extractModelRefs(workflowID, *workflowJSON)
		if err := s.modelRefRepo.BatchCreate(refs); err != nil {
			return nil, err
		}
	}

	return w, nil
}

func (s *WorkflowService) Delete(userID uint, workflowID uint) error {
	w, err := s.workflowRepo.FindByID(workflowID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrWorkflowNotFound
		}
		return err
	}
	if w.UserID != userID {
		return ErrNotOwner
	}
	return s.workflowRepo.Delete(workflowID)
}

func (s *WorkflowService) List(params repository.WorkflowListParams) ([]model.Workflow, int64, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 50 {
		params.PageSize = 20
	}
	return s.workflowRepo.List(params)
}

func (s *WorkflowService) Like(userID, workflowID uint) error {
	exists, err := s.likeRepo.Exists(userID, workflowID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if err := s.likeRepo.Create(&model.Like{UserID: userID, WorkflowID: workflowID}); err != nil {
		return err
	}
	return s.workflowRepo.IncrLikeCount(workflowID, 1)
}

func (s *WorkflowService) Unlike(userID, workflowID uint) error {
	exists, err := s.likeRepo.Exists(userID, workflowID)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if err := s.likeRepo.Delete(userID, workflowID); err != nil {
		return err
	}
	return s.workflowRepo.IncrLikeCount(workflowID, -1)
}

func (s *WorkflowService) Star(userID, workflowID uint) error {
	exists, err := s.starRepo.Exists(userID, workflowID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if err := s.starRepo.Create(&model.Star{UserID: userID, WorkflowID: workflowID}); err != nil {
		return err
	}
	return s.workflowRepo.IncrStarCount(workflowID, 1)
}

func (s *WorkflowService) Unstar(userID, workflowID uint) error {
	exists, err := s.starRepo.Exists(userID, workflowID)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if err := s.starRepo.Delete(userID, workflowID); err != nil {
		return err
	}
	return s.workflowRepo.IncrStarCount(workflowID, -1)
}

func (s *WorkflowService) IsLiked(userID, workflowID uint) (bool, error) {
	return s.likeRepo.Exists(userID, workflowID)
}

func (s *WorkflowService) IsStarred(userID, workflowID uint) (bool, error) {
	return s.starRepo.Exists(userID, workflowID)
}

func (s *WorkflowService) IncrViewCount(workflowID uint) error {
	return s.workflowRepo.IncrViewCount(workflowID)
}

func (s *WorkflowService) extractModelRefs(workflowID uint, workflowJSON string) []model.ModelRef {
	extracted, err := ParseWorkflowModels(workflowJSON)
	if err != nil || len(extracted) == 0 {
		return nil
	}

	refs := make([]model.ModelRef, 0, len(extracted))
	for _, m := range extracted {
		refs = append(refs, model.ModelRef{
			WorkflowID:  workflowID,
			ModelName:   m.ModelName,
			ModelType:   m.ModelType,
			NodeID:      m.NodeID,
			DownloadURL: fmt.Sprintf("https://civitai.com/models?query=%s", m.ModelName),
		})
	}
	return refs
}
