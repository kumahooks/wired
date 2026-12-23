// Package logging implements the application's centralized in-memory log service.
package logging

import (
	"sync"
	"time"
)

const maxLogs = 1000

// Level marks a log's severity.
type Level string

const (
	LevelDebug   Level = "DEBUG"
	LevelInfo    Level = "INFO"
	LevelWarning Level = "WARNING"
)

// Log is a single log record stored by the service.
type Log struct {
	Sequence  uint64
	Timestamp time.Time
	Level     Level
	Origin    string
	Message   string
}

// Logger stores a bounded ring of log entries.
type Logger struct {
	mutex sync.RWMutex

	logs []Log  // logs stores at most maxLogs records.
	head int    // head is the index of the oldest retained record.
	next uint64 // next is the sequence number assigned to the next appended entry.
}

// New returns an empty Logger.
func New() *Logger {
	return &Logger{logs: make([]Log, 0, maxLogs)}
}

// Append records a log entry stamped with the current local time, evicting the oldest entry when the ring is full.
// The origin is optional and may be empty.
func (logger *Logger) Append(level Level, origin string, message string) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()

	log := Log{
		Sequence:  logger.next,
		Timestamp: time.Now(),
		Level:     level,
		Origin:    origin,
		Message:   message,
	}

	if len(logger.logs) < maxLogs {
		logger.logs = append(logger.logs, log)
	} else {
		logger.logs[logger.head] = log
		logger.head = (logger.head + 1) % maxLogs
	}

	logger.next++
}

// Bounds returns the sequence number of the oldest retained entry and the sequence number that the next appended entry
// will receive. Retained entries therefore occupy the half-open sequence range [oldest, next).
func (logger *Logger) Bounds() (oldest uint64, next uint64) {
	logger.mutex.RLock()
	defer logger.mutex.RUnlock()

	return logger.next - uint64(len(logger.logs)), logger.next
}

// Logs returns a copy of every retained log in append order.
func (logger *Logger) Logs() []Log {
	logger.mutex.RLock()
	defer logger.mutex.RUnlock()

	return logger.logsFromLocked(0, maxLogs)
}

// LogsFrom returns a copy of up to limit retained entries starting at sequence start.
func (logger *Logger) LogsFrom(start uint64, limit int) []Log {
	if limit <= 0 {
		return nil
	}

	logger.mutex.RLock()
	defer logger.mutex.RUnlock()

	return logger.logsFromLocked(start, limit)
}

// Tail returns a copy of up to the last limit retained logs in append order.
func (logger *Logger) Tail(limit int) []Log {
	if limit <= 0 {
		return nil
	}

	logger.mutex.RLock()
	defer logger.mutex.RUnlock()

	count := len(logger.logs)
	if count == 0 {
		return nil
	}
	if limit > count {
		limit = count
	}

	return logger.logsFromLocked(logger.next-uint64(limit), limit)
}

// logsFromLocked copies entries starting at sequence start.
func (logger *Logger) logsFromLocked(start uint64, limit int) []Log {
	count := len(logger.logs)
	if count == 0 || limit <= 0 {
		return nil
	}

	oldest := logger.next - uint64(count)
	if start < oldest {
		start = oldest
	}
	if start >= logger.next {
		return nil
	}

	available := logger.next - start
	if uint64(limit) > available {
		limit = int(available)
	}

	result := make([]Log, limit)
	offset := int(start - oldest)
	for index := range limit {
		result[index] = logger.logs[(logger.head+offset+index)%count]
	}

	return result
}
