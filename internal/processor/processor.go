package processor

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/assylzhan-a/databus/internal/config"
	"github.com/assylzhan-a/databus/internal/models"
)

type EventProcessor struct {
	store      eventStoreInterface
	logger     *log.Logger
	ctx        context.Context
	cancelFunc context.CancelFunc
	wg         sync.WaitGroup
	config     *config.ProcessorConfig
}

type eventStoreInterface interface {
	GetEventChannel() <-chan models.Event
}

func NewEventProcessor(store eventStoreInterface, logger *log.Logger, cfg *config.ProcessorConfig) *EventProcessor {
	ctx, cancel := context.WithCancel(context.Background())
	return &EventProcessor{
		store:      store,
		logger:     logger,
		ctx:        ctx,
		cancelFunc: cancel,
		config:     cfg,
	}
}

func (p *EventProcessor) Start() {
	for i := 0; i < p.config.NumWorkers; i++ {
		p.wg.Add(1)
		go p.processEvents(i)
	}
}

func (p *EventProcessor) Stop() {
	p.cancelFunc()
	p.wg.Wait()
}

func (p *EventProcessor) processEvents(workerID int) {
	defer p.wg.Done()

	p.logger.Printf("Worker %d started", workerID)

	eventChan := p.store.GetEventChannel()

	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				p.logger.Printf("Worker %d shutting down: channel closed", workerID)
				return
			}

			processed := p.processEvent(event)
			p.publishEvent(processed)

		case <-p.ctx.Done():
			p.logger.Printf("Worker %d shutting down: context cancelled", workerID)
			return
		}
	}
}

func (p *EventProcessor) processEvent(event models.Event) models.ProcessedEvent {
	originalPayload := event.Payload

	processedEvent := models.ProcessedEvent{
		Event:           event,
		OriginalPayload: originalPayload,
		ProcessedAt:     time.Now(),
	}

	processedEvent.Payload = strings.ToUpper(event.Payload)

	return processedEvent
}

func (p *EventProcessor) publishEvent(event models.ProcessedEvent) {
	p.logger.Printf("Processed event: ID=%s, Original=%s, Processed=%s, ProcessedAt=%v",
		event.ID, event.OriginalPayload, event.Payload, event.ProcessedAt)
}
