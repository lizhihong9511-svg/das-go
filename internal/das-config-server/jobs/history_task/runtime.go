package history_task

import "sync"

var defaultStorageTask struct {
	sync.RWMutex
	task *StorageTask
}

func SetDefaultStorageTask(task *StorageTask) {
	defaultStorageTask.Lock()
	defaultStorageTask.task = task
	defaultStorageTask.Unlock()
}

func DefaultStorageTask() *StorageTask {
	defaultStorageTask.RLock()
	defer defaultStorageTask.RUnlock()
	return defaultStorageTask.task
}
