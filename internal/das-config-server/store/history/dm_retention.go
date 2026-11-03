package history_store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

func (s *dmStore) partitionExpired(t, cutoff time.Time) bool {
	return s.retention.enabled && !s.partitionStart(t).AddDate(0, 0, s.interval).After(cutoff)
}

// expiredTable accepts only complete, correctly aligned history partition names.
func (s *dmStore) expiredTable(table string, cutoff time.Time) bool {
	if !strings.HasPrefix(table, s.prefix) || len(table) != len(s.prefix)+8 {
		return false
	}
	start, err := time.ParseInLocation("20060102", strings.TrimPrefix(table, s.prefix), s.startDate.Location())
	return err == nil && start.Year() > 0 && s.tableName(start) == table && s.partitionExpired(start, cutoff)
}

func (s *dmStore) cleanupExpired(ctx context.Context, cutoff time.Time) error {
	names, err := s.listHistoryTables(ctx)
	if err != nil {
		return fmt.Errorf("枚举DM历史分表失败: %w", err)
	}
	sort.Strings(names)
	var failures []error
	candidates, deleted := 0, 0
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		if !s.expiredTable(name, cutoff) {
			continue
		}
		candidates++
		removed, err := s.dropExpiredTable(ctx, name, cutoff)
		if err != nil {
			log.Errorf("删除DM历史分表%s.%s失败: %v", s.schema, name, err)
			failures = append(failures, err)
			continue
		}
		if removed {
			deleted++
			log.Infof("已删除过期DM历史分表: %s.%s", s.schema, name)
		}
	}
	log.Infof("DM历史清理完成: 截止时间=%s, 候选分表=%d, 已删除=%d, 错误=%d", cutoff.Format(time.RFC3339), candidates, deleted, len(failures))
	return errors.Join(failures...)
}

func (s *dmStore) listHistoryTables(ctx context.Context) ([]string, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	var names []string
	err := s.db.WithContext(ctx).Raw("SELECT TABLE_NAME FROM ALL_TABLES WHERE OWNER = ?", s.schema).Scan(&names).Error
	return names, err
}

func (s *dmStore) dropExpiredTable(ctx context.Context, table string, cutoff time.Time) (bool, error) {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return false, ErrStoreClosed
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if !s.expiredTable(table, cutoff) {
		return false, fmt.Errorf("拒绝删除非过期DM历史分表: %s", table)
	}
	// Recheck the catalog, not the positive existence cache. A previous attempt
	// can have succeeded even when its client saw a timeout.
	exists, err := s.lookupTable(ctx, table)
	if err != nil {
		return false, err
	}
	if !exists {
		s.forgetTable(table)
		return false, nil
	}
	dropErr := s.db.WithContext(ctx).Exec("DROP TABLE " + s.qualifiedTable(table)).Error
	// Never leave a positive cache entry after an ambiguous DDL result.
	s.forgetTable(table)
	if dropErr != nil {
		if stillExists, checkErr := s.lookupTable(ctx, table); checkErr == nil && !stillExists {
			return true, nil
		}
		return false, fmt.Errorf("删除DM历史分表%s失败: %w", table, dropErr)
	}
	return true, nil
}

func (s *dmStore) forgetTable(table string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.exists, table)
	delete(s.createLocks, table)
}
