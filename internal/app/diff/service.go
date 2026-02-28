package diff

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"

	"repoloc/internal/app/common"
	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
)

type Input struct {
	Root string
	From string
	To   string
	Mode model.Mode
}

type Deps struct {
	Git       ports.GitPort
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

	beforeBranch, afterBranch := "", ""
	beforeCommit, afterCommit := "", ""

	if s.deps.Git.IsRepo(in.Root) {
		// "after" metadata is current HEAD branch/commit
		b, _ := s.deps.Git.CurrentBranch(in.Root)
		h, _ := s.deps.Git.HeadCommit(in.Root)
		afterBranch, afterCommit = b, h

		bc, err := s.deps.Git.ResolveCommit(in.Root, in.From)
		if err != nil {
			return fmt.Errorf("resolve --from: %w", err)
		}
		ac, err := s.deps.Git.ResolveCommit(in.Root, in.To)
		if err != nil {
			return fmt.Errorf("resolve --to: %w", err)
		}
		beforeCommit, afterCommit = bc, ac

		// branch names for refs are not always resolvable; keep afterBranch as current, beforeBranch blank.
		beforeBranch = ""
	}

	patch, err := s.deps.Git.Diff(in.Root, in.From, in.To)
	if err != nil {
		return fmt.Errorf("git diff: %w", err)
	}

	// Minimal diff parsing: count + / - per file from unified diff.
	// Ignore headers: +++/---, @@, diff --git, index.
	fileStats := map[string]struct {
		add int
		del int
	}{}

	var curFile string
	sc := bufio.NewScanner(bytes.NewReader(patch))
	for sc.Scan() {
		line := sc.Text()

		if strings.HasPrefix(line, "diff --git ") {
			// Example: diff --git a/path b/path
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				// Use b/path as canonical, strip "b/"
				p := parts[3]
				p = strings.TrimPrefix(p, "b/")
				curFile = p
			}
			continue
		}
		if curFile == "" {
			continue
		}

		if strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ") {
			continue
		}
		if strings.HasPrefix(line, "@@") || strings.HasPrefix(line, "index ") {
			continue
		}

		if strings.HasPrefix(line, "+") {
			st := fileStats[curFile]
			st.add++
			fileStats[curFile] = st
			continue
		}
		if strings.HasPrefix(line, "-") {
			st := fileStats[curFile]
			st.del++
			fileStats[curFile] = st
			continue
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}

	var records []model.DiffRecord
	for file, st := range fileStats {
		lang := s.deps.Detector.Detect(file)
		_ = s.deps.Analyzers.Get(lang) // reserved for future (function mode + comment exclusion)

		// Apply min(added, deleted) rule for Modified; keep "Code" same as raw for now.
		m := model.DiffMetrics{}
		common.ApplyModifiedRule(st.add, st.del, &m, false)
		common.ApplyModifiedRule(st.add, st.del, &m, true) // placeholder: treat all as code for now

		records = append(records, model.DiffRecord{
			FilePath:     file,
			FunctionName: "",
			Metrics:      m,
		})
	}

	meta := model.DiffMeta{
		DirectoryName:  dirName,
		BeforeBranch:   beforeBranch,
		BeforeCommitID: beforeCommit,
		AfterBranch:    afterBranch,
		AfterCommitID:  afterCommit,
	}
	return s.deps.Reporter.WriteDiff(meta, in.Mode, records)
}
