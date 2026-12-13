package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/burningalchemist/sql_exporter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
)

const (
	contentTypeHeader     string = "Content-Type"
	contentLengthHeader   string = "Content-Length"
	contentEncodingHeader string = "Content-Encoding"
	acceptEncodingHeader  string = "Accept-Encoding"
	scrapeTimeoutHeader   string = "X-Prometheus-Scrape-Timeout-Seconds"
)

const (
	prometheusHeaderErr = "Failed to parse timeout from Prometheus header"
	noMetricsGathered   = "No metrics gathered"
	noMetricsEncoded    = "No metrics encoded"
)

// ExporterHandlerFor returns an http.Handler for the provided Exporter.
func ExporterHandlerFor(exporter sql_exporter.Exporter, registry prometheus.Gatherer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := contextFor(req, exporter)
		defer cancel()

		// Job filters belong to the request, so set them on this request's copy of the exporter, not the shared one.
		exp := exporter.WithContext(ctx)

		// Parse the query params and set the job filters if any
		jobFilters := req.URL.Query()["jobs[]"]
		if err := exp.SetJobFilters(jobFilters); err != nil {
			slog.Warn("Error setting job filters, ignoring", "error", err)
			http.Error(w, "Error setting job filters: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Go through prometheus.Gatherers to sanitize and sort metrics.
		gatherer := prometheus.Gatherers{exp, registry}
		mfs, err := gatherer.Gather()
		if err != nil {
			if multiErr, ok := errors.AsType[prometheus.MultiError](err); ok {
				for _, err := range multiErr {
					if errors.Is(err, context.DeadlineExceeded) {
						slog.Error("Timeout while collecting metrics", "error", err)
					} else {
						slog.Error("Error gathering metrics", "error", err)
					}
				}
			} else {
				slog.Error("Error gathering metrics", "error", err)
			}
			if len(mfs) == 0 {
				slog.Error("No metrics gathered", "error", err)
				http.Error(w, noMetricsGathered+", "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		// Filter the scrape_errors_total metric family to only include metrics for the jobs in the jobFilters list.
		mfs = exp.FilterScrapeErrorsTotal(mfs)

		contentType := expfmt.NegotiateAccept(req.Header, expfmt.DefaultAcceptedFormats()...)
		buf := getBuf()
		defer giveBuf(buf)
		writer, encoding := decorateWriter(req, buf)
		enc := expfmt.NewEncoder(writer, contentType)
		var errs prometheus.MultiError
		for _, mf := range mfs {
			if err := enc.Encode(mf); err != nil {
				errs = append(errs, err)
				slog.Error("Error encoding metric family", "name", mf.GetName(), "error", err)

			}
		}
		if closer, ok := writer.(io.Closer); ok {
			err := closer.Close()
			if err != nil {
				errs = append(errs, err)
				slog.Error("Error closing encoder", "error", err)
			}
		}
		if errs.MaybeUnwrap() != nil && buf.Len() == 0 {
			slog.Error("No metrics encoded", "error", errs)
			http.Error(w, noMetricsEncoded+", "+errs.Error(), http.StatusInternalServerError)
			return
		}
		header := w.Header()
		header.Set(contentTypeHeader, string(contentType))
		header.Set(contentLengthHeader, strconv.Itoa(buf.Len()))
		if encoding != "" {
			header.Set(contentEncodingHeader, encoding)
		}
		_, _ = w.Write(buf.Bytes())
	})
}

func contextFor(req *http.Request, exporter sql_exporter.Exporter) (context.Context, context.CancelFunc) {
	timeout := time.Duration(0)
	globals := exporter.Globals()
	configTimeout := time.Duration(globals.ScrapeTimeout)
	// If a timeout is provided in the Prometheus header, use it.
	if v := req.Header.Get(scrapeTimeoutHeader); v != "" {
		timeoutSeconds, err := strconv.ParseFloat(v, 64)
		if err != nil {
			switch {
			case errors.Is(err, strconv.ErrSyntax):
				slog.Error("Failed to parse timeout from Prometheus header", "error", err)
			case errors.Is(err, strconv.ErrRange):
				slog.Error(prometheusHeaderErr, "error", err)
			}
		} else {
			timeout = time.Duration(timeoutSeconds * float64(time.Second))

			// Subtract the timeout offset, unless the result would be negative or zero.
			timeoutOffset := time.Duration(globals.TimeoutOffset)
			if timeoutOffset > timeout {
				slog.Error("global.scrape_timeout_offset is greater than Prometheus' scraping timeout, ignoring",
					"timeout", timeout, "timeoutOffset", timeoutOffset)
			} else {
				timeout -= timeoutOffset
			}
		}
	}

	// If the configured scrape timeout is more restrictive, use that instead.
	if configTimeout > 0 && (timeout <= 0 || configTimeout < timeout) {
		timeout = configTimeout
	}

	if timeout <= 0 {
		return context.Background(), func() {}
	}
	return context.WithTimeout(context.Background(), timeout)
}
