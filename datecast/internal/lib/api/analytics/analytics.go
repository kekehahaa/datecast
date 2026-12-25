
package analytics

import (
	"context"
	"fmt"
	"kekehaha/urlshortener/internal/lib/api/headers"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/middleware"
)

type URLStat interface {
	SaveURLStatsBatch(clickEvents []ClickEvent) error
}

type ClickEvent struct {
	Alias       string `json:"alias"`
	IP          string `json:"ip_address"`
	UserAgent   string `json:"user_agent"`
	CountryCode int    `json:"country_code,omitempty"`
	Country     string `json:"country,omitempty"`
	RequestID   string `json:"request_id"`
}

func NewClickEvent(r *http.Request, alias string) (*ClickEvent, error) {
	const op = "analytics.NewClickEvent"

	ip, err := headers.GetIP(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &ClickEvent{
		Alias:     alias,
		IP:        ip,
		UserAgent: headers.GetUserAgent(r),
		RequestID: middleware.GetReqID(r.Context()),
	}, nil
}

type AnalyticsService struct {
	eventsChan chan ClickEvent
}

func NewAnalyticsService(ctx context.Context, mysqlStorage URLStat, bufferSize int, wg *sync.WaitGroup) *AnalyticsService {
	svc := &AnalyticsService{
		eventsChan: make(chan ClickEvent, bufferSize),
	}

	wg.Add(1)
	go svc.processEvents(ctx, mysqlStorage, wg)

	return svc
}

func (s *AnalyticsService) LogClick(event ClickEvent) error {
	const op = "analytics.LogClick"

	select {
	case s.eventsChan <- event:
		return nil
	default:
		return fmt.Errorf("%s: %s", op, "buffer overhealmed")
	}
}

func (s *AnalyticsService) processEvents(ctx context.Context, urlStat URLStat, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	batch := make([]ClickEvent, 0, 100)

	for {
		select {
		case event := <-s.eventsChan:
			batch = append(batch, event)

			if len(batch) >= 100 {
				_ = urlStat.SaveURLStatsBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				_ = urlStat.SaveURLStatsBatch(batch)
				batch = batch[:0]
			}

		case <-ctx.Done():
			if len(batch) > 0 {
				_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = urlStat.SaveURLStatsBatch(batch)
			}
			close(s.eventsChan)
			return
		}
	}
}
