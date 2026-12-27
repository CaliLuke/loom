package health

import (
	"context"
	"encoding/xml"
	"fmt"
	"regexp"
	"sort"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/CaliLuke/loom/clue/log"
)

type (
	// Checker exposes a health check.
	Checker interface {
		// Check that all dependencies are healthy. Check returns true
		// if the service is healthy. The returned Health struct
		// contains the health status of each dependency.
		Check(context.Context) (*Health, bool)
	}

	// Health status of a service.
	Health struct {
		// Uptime of service in seconds.
		Uptime int64 `json:"uptime"`
		// Version of service.
		Version string `json:"version"`
		// Status of each dependency indexed by service name.
		// "OK" if dependency is healthy, "NOT OK" otherwise.
		Status map[string]string `json:"status,omitempty"`
	}

	// checker is a Checker that checks the health of the given
	// dependencies.
	checker struct {
		deps []Pinger
	}

	// mp is used to marshal a map to xml.
	mp map[string]string
)

// Preserve the existing element form for simple dependency names. Other names
// are attribute values, so the XML encoder escapes them as data.
var dependencyElement = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// MarshalXML encodes a health report with dependencies in name order.
func (h Health) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.Encode(struct {
		XMLName xml.Name `xml:"health"`
		Uptime  int64    `xml:"uptime"`
		Version string   `xml:"version"`
		Status  mp       `xml:"status"`
	}{
		Uptime:  h.Uptime,
		Version: h.Version,
		Status:  h.Status,
	})
}

func (m mp) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if len(m) == 0 {
		return nil
	}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		element := xml.StartElement{Name: xml.Name{Local: k}}
		if !dependencyElement.MatchString(k) {
			element.Name.Local = "dependency"
			element.Attr = []xml.Attr{{Name: xml.Name{Local: "name"}, Value: k}}
		}
		if err := e.EncodeElement(m[k], element); err != nil {
			return err
		}
	}
	return e.EncodeToken(start.End())
}

// Version of service, initialized at compiled time.
var Version string

// StartedAt is the time the service was started.
var StartedAt = time.Now()

// Create a Checker that checks the health of the given dependencies.
func NewChecker(deps ...Pinger) Checker {
	return &checker{
		deps: deps,
	}
}

func (c *checker) Check(ctx context.Context) (*Health, bool) {
	res := &Health{
		Uptime:  int64(time.Since(StartedAt).Seconds()),
		Version: Version,
		Status:  make(map[string]string),
	}
	healthy := true
	// Extract tracing information from parent context for use in new contexts.
	spanCtx := trace.SpanFromContext(ctx).SpanContext()
	tracer := trace.SpanFromContext(ctx).TracerProvider().Tracer("github.com/CaliLuke/loom/clue/health")
	type pingResult struct {
		name string
		err  error
	}
	results := make(chan pingResult, len(c.deps))
	var wg sync.WaitGroup
	for _, dep := range c.deps {
		wg.Add(1)
		go func(dep Pinger) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					err := fmt.Errorf("health ping panic: %v", r)
					results <- pingResult{name: dep.Name(), err: err}
				}
			}()
			logCtx := trace.ContextWithSpanContext(ctx, spanCtx)
			logCtx = log.With(logCtx, log.KV{K: "dep", V: dep.Name()})
			spanName := fmt.Sprintf("health.ping.%s", dep.Name())
			logCtx, span := tracer.Start(logCtx, spanName,
				trace.WithSpanKind(trace.SpanKindClient),
				trace.WithAttributes(attribute.KeyValue{Key: "name", Value: attribute.StringValue(spanName)}),
			)
			defer span.End()

			if err := dep.Ping(logCtx); err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, "ping failed")
				log.Error(ctx, err, log.KV{K: "msg", V: "ping failed"})
				results <- pingResult{name: dep.Name(), err: err}
				return
			}
			span.SetStatus(codes.Ok, "ping successful")
			results <- pingResult{name: dep.Name()}
		}(dep)
	}
	wg.Wait()
	close(results)
	for result := range results {
		res.Status[result.name] = "OK"
		if result.err != nil {
			res.Status[result.name] = "NOT OK"
			healthy = false
		}
	}
	return res, healthy
}
