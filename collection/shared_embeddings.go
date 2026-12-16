package collection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Ask Git about the collection, independent of the caller's checkout. A
// collection can be untrusted. Don't follow a copied .git pointer into an
// unrelated repository without a matching worktree registration.
func sharedEmbeddingDir(ctx context.Context, path, profile string) string {
	cmd := exec.CommandContext(ctx, "git", "-C", path, "rev-parse", "--path-format=absolute", "--git-common-dir", "--absolute-git-dir", "--show-toplevel")
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 3 {
		return ""
	}
	common, admin, root := lines[0], lines[1], lines[2]
	if !filepath.IsAbs(common) {
		return ""
	}
	marker := filepath.Join(root, ".git")
	if common == admin {
		if marker != admin {
			return ""
		}
	} else {
		if filepath.Dir(admin) != filepath.Join(common, "worktrees") {
			return ""
		}
		back, err := os.ReadFile(filepath.Join(admin, "gitdir"))
		if err != nil {
			return ""
		}
		target := strings.TrimSuffix(string(back), "\n")
		if !filepath.IsAbs(target) {
			target = filepath.Join(admin, target)
		}
		if target != marker {
			return ""
		}
	}
	return filepath.Join(common, "means-embeddings-"+profile)
}

// Each input has its own atomically replaced file. Writers never need to
// merge snapshots or prune another checkout's version of the same document.
func (s *embeddingStore) sharedFile(hash string) (string, error) {
	info, err := os.Lstat(s.shared)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("shared embedding cache %q must be a directory", s.shared)
	}
	file := filepath.Join(s.shared, hash)
	return file, embeddingRegularFile(file)
}

func (s *embeddingStore) sharedVector(hash string) ([]float32, error) {
	if s.shared == "" {
		return nil, nil
	}
	file, err := s.sharedFile(hash)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sum, payload, ok := strings.Cut(string(data), "\n")
	var vector []float32
	if !ok || sum != contentHash(s.profile+hash+payload) || json.Unmarshal([]byte(payload), &vector) != nil || !validVector(vector, s.cfg.Dimensions) {
		return nil, nil
	}
	return vector, nil
}

func (s *embeddingStore) publish(r embeddingRecord) error {
	if s.shared == "" {
		return nil
	}
	if err := os.Mkdir(s.shared, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	file, err := s.sharedFile(r.Hash)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(r.Vector)
	if err != nil {
		return err
	}
	sum := contentHash(s.profile + r.Hash + string(payload))
	return replaceCacheFile(file, append([]byte(sum+"\n"), payload...))
}

// A broken shared entry must not prevent local checkpoints or hide other
// usable entries. Report only the first failure per operation.
func (s *embeddingStore) warnShared(err error) {
	if s.sharedWarning == "" {
		s.sharedWarning = fmt.Sprintf("shared embedding cache unavailable for this input, using local cache: %v", err)
		s.report("Warning: %s", s.sharedWarning)
	}
}

func (s *embeddingStore) share(record embeddingRecord) {
	if err := s.publish(record); err != nil {
		s.warnShared(err)
	}
}

// Reuse only exact inputs. Search and doctor populate this in-memory snapshot
// without writing it. Embed also exports pre-existing local cache entries.
func (s *embeddingStore) reuse(id, hash string, export bool) bool {
	if s.foreign {
		return false
	}
	record, local := s.records[id]
	local = local && record.Hash == hash
	if s.rebuilding || (local && !export) {
		return local
	}
	vector, err := s.sharedVector(hash)
	if err != nil {
		s.warnShared(err)
		return local
	}
	if local {
		if vector == nil {
			s.share(record)
		}
		return true
	}
	if vector == nil {
		return false
	}
	s.records[id] = embeddingRecord{id, hash, vector}
	s.dirty = true
	return true
}
