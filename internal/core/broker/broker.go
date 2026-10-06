// Package broker implements a minimal pub/sub message events broker.
package broker

import (
	"context"
	"sync"
)

// subscriberBufferSize is the channel capacity. A full buffer drops the event for that subscriber.
const subscriberBufferSize = 64

// Broker delivers published values to every active subscriber.
type Broker[T any] struct {
	mutex sync.RWMutex
	subs  map[chan T]struct{}
	done  chan struct{}
}

// New builds an empty broker.
func New[T any]() *Broker[T] {
	return &Broker[T]{
		subs: make(map[chan T]struct{}),
		done: make(chan struct{}),
	}
}

// Subscribe registers a new subscriber and returns its delivery channel.
func (broker *Broker[T]) Subscribe(ctx context.Context) <-chan T {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()

	select {
	case <-broker.done:
		closed := make(chan T)
		close(closed)

		return closed
	default:
	}

	sub := make(chan T, subscriberBufferSize)
	broker.subs[sub] = struct{}{}

	go func() {
		<-ctx.Done()

		broker.mutex.Lock()
		defer broker.mutex.Unlock()

		select {
		case <-broker.done:
			return
		default:
		}

		if _, subscribed := broker.subs[sub]; !subscribed {
			return
		}

		delete(broker.subs, sub)
		close(sub)
	}()

	return sub
}

// Publish delivers value to every active subscriber.
func (broker *Broker[T]) Publish(value T) {
	broker.mutex.RLock()
	defer broker.mutex.RUnlock()

	select {
	case <-broker.done:
		return
	default:
	}

	for sub := range broker.subs {
		select {
		case sub <- value:
		default:
		}
	}
}

// Shutdown unsubscribes every active subscriber, closing their channels.
func (broker *Broker[T]) Shutdown() {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()

	select {
	case <-broker.done:
		return
	default:
	}

	close(broker.done)

	for sub := range broker.subs {
		close(sub)
	}

	broker.subs = make(map[chan T]struct{})
}
