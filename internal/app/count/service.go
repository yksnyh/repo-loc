package count

import (
	"fmt"

	"repoloc/internal/app/common"
	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
)

type Input struct {
	Root string
	Mode model.Mode
}

type Deps struct {
	Git       ports.GitPort
	Walker    ports.FileWalkPort
	Detector  ports.DetectorPort
	Analyzers ports.AnalyzerRegistry
	Reporter  model.Reporter
}

type Service struct {
	deps Deps
}

func NewService(d Deps) *Service { return &Service{deps: d} }

func (s *Service) Run(in Input) error {
	dirName := common.DirName(in.Root)

	branch, commit := "", ""
	if s.deps.Git.IsRepo(in.Root) {
		b, err := s.deps.Git.CurrentBranch(in.Root)
		if err != nil {
			return fmt.Errorf("git branch: %w", err)
		}
		c, err := s.deps.Git.HeadCommit(in.Root)
		if err != nil {
			return fmt.Errorf("git head commit: %w", err)
		}
		branch, commit = b, c
	}

	files, err := s.deps.Walker.ListFiles(in.Root)
	if err != nil {
		return fmt.Errorf("list files: %w", err)
	}

	var records []model.CountRecord
	for _, fe := range files {
		lang := s.deps.Detector.Detect(fe.RelPath)
		an := s.deps.Analyzers.Get(lang)

		content, err := common.ReadFile(fe.AbsPath)
		if err != nil {
			return err
		}

		sections, err := an.AnalyzeCount(content, lang, in.Mode)
		if err != nil {
			return fmt.Errorf("analyze: %s: %w", fe.RelPath, err)
		}

		for _, sec := range sections {
			sec.Metrics.Code = common.CalcCode(sec.Metrics.Total, sec.Metrics.Blank, sec.Metrics.Comment)
			records = append(records, model.CountRecord{
				FilePath:     fe.RelPath,
				FunctionName: sec.FunctionName,
				Metrics:      sec.Metrics,
			})
		}
	}

	meta := model.CountMeta{
		DirectoryName: dirName,
		Branch:        branch,
		CommitID:      commit,
	}
	return s.deps.Reporter.WriteCount(meta, in.Mode, records)
}
