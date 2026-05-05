package worker

import (
	"context"
	"log"
	"time"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/service"
)

type CleanupWorker struct {
	adminService service.AdminService
	interval     time.Duration
	stopCh       chan struct{}
}

func NewCleanupWorker(adminService service.AdminService, interval time.Duration) *CleanupWorker {
	return &CleanupWorker{
		adminService: adminService,
		interval:     interval,
		stopCh:       make(chan struct{}),
	}
}

func (w *CleanupWorker) Start() {
	go func() {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()

		log.Printf("CleanupWorker started, running every %v", w.interval)

		for {
			select {
			case <-ticker.C:
				w.runCleanup()
			case <-w.stopCh:
				log.Println("CleanupWorker stopped")
				return
			}
		}
	}()
}

func (w *CleanupWorker) Stop() {
	close(w.stopCh)
}

func (w *CleanupWorker) runCleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	log.Println("[CleanupWorker] Starting expired files cleanup...")
	count, err := w.adminService.CleanupExpiredFiles(ctx)
	if err.IsErr() {
		log.Printf("[CleanupWorker] Failed to cleanup expired files: %v\n", err)
	} else if count > 0 {
		log.Printf("[CleanupWorker] Successfully cleaned up %d expired files\n", count)
	}

	log.Println("[CleanupWorker] Starting expired blacklist cleanup...")
	bCount, bErr := w.adminService.PurgeExpiredBlacklist(ctx)
	if bErr.IsErr() {
		log.Printf("[CleanupWorker] Failed to cleanup expired blacklist: %v\n", bErr)
	} else if bCount > 0 {
		log.Printf("[CleanupWorker] Successfully cleaned up %d expired tokens\n", bCount)
	}
}
