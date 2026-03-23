package dubbl

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
		WithOrganizationID("org_123"),
	)
}

func TestInvoicesListIncludesAllFilters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Helper()

		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/invoices" {
			t.Fatalf("expected /invoices path, got %s", r.URL.Path)
		}

		query := r.URL.Query()
		if query.Get("page") != "2" {
			t.Fatalf("expected page query, got %q", query.Get("page"))
		}
		if query.Get("limit") != "25" {
			t.Fatalf("expected limit query, got %q", query.Get("limit"))
		}
		if query.Get("sortBy") != "issueDate" {
			t.Fatalf("expected sortBy query, got %q", query.Get("sortBy"))
		}
		if query.Get("sortOrder") != "desc" {
			t.Fatalf("expected sortOrder query, got %q", query.Get("sortOrder"))
		}
		if query.Get("search") != "acme" {
			t.Fatalf("expected search query, got %q", query.Get("search"))
		}
		if query.Get("status") != "sent" {
			t.Fatalf("expected status query, got %q", query.Get("status"))
		}
		if query.Get("contactId") != "contact_123" {
			t.Fatalf("expected contactId query, got %q", query.Get("contactId"))
		}
		if query.Get("from") != "2026-01-01" {
			t.Fatalf("expected from query, got %q", query.Get("from"))
		}
		if query.Get("to") != "2026-01-31" {
			t.Fatalf("expected to query, got %q", query.Get("to"))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"pagination":{"page":2,"limit":25,"total":0,"totalPages":0}}`)
	})

	_, err := client.Invoices.List(context.Background(), &InvoiceListParams{
		ListParams: ListParams{
			Page:      Int(2),
			Limit:     Int(25),
			SortBy:    String("issueDate"),
			SortOrder: String("desc"),
			Search:    String("acme"),
		},
		Status:    String("sent"),
		ContactID: String("contact_123"),
		From:      String("2026-01-01"),
		To:        String("2026-01-31"),
	})
	if err != nil {
		t.Fatalf("listing invoices: %v", err)
	}
}

func TestQuotesListUsesCamelCaseContactID(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Helper()

		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/quotes" {
			t.Fatalf("expected /quotes path, got %s", r.URL.Path)
		}

		query := r.URL.Query()
		if query.Get("contactId") != "contact_456" {
			t.Fatalf("expected contactId query, got %q", query.Get("contactId"))
		}
		if query.Get("contact_id") != "" {
			t.Fatalf("did not expect snake_case contact_id query, got %q", query.Get("contact_id"))
		}
		if query.Get("from") != "2026-02-01" {
			t.Fatalf("expected from query, got %q", query.Get("from"))
		}
		if query.Get("to") != "2026-02-28" {
			t.Fatalf("expected to query, got %q", query.Get("to"))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"pagination":{"page":1,"limit":20,"total":0,"totalPages":0}}`)
	})

	_, err := client.Quotes.List(context.Background(), &QuoteListParams{
		ListParams: ListParams{Limit: Int(20)},
		Status:     String("draft"),
		ContactID:  String("contact_456"),
		From:       String("2026-02-01"),
		To:         String("2026-02-28"),
	})
	if err != nil {
		t.Fatalf("listing quotes: %v", err)
	}
}

func TestQuoteUpdateUsesCamelCaseJSONFields(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Helper()

		if r.Method != http.MethodPut {
			t.Fatalf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/quotes/quote_123" {
			t.Fatalf("expected /quotes/quote_123 path, got %s", r.URL.Path)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}

		for _, key := range []string{"contactId", "currencyCode", "issueDate", "expiryDate", "lines"} {
			if _, ok := payload[key]; !ok {
				t.Fatalf("expected JSON key %q in payload: %#v", key, payload)
			}
		}
		for _, key := range []string{"contact_id", "issue_date", "expiry_date", "line_items"} {
			if _, ok := payload[key]; ok {
				t.Fatalf("did not expect snake_case JSON key %q in payload: %#v", key, payload)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"quote":{"id":"quote_123"}}`)
	})

	_, err := client.Quotes.Update(context.Background(), "quote_123", &UpdateQuoteParams{
		ContactID:  String("contact_789"),
		Currency:   String("USD"),
		IssueDate:  String("2026-03-01"),
		ExpiryDate: String("2026-03-31"),
		Reference:  String("QUOTE-42"),
		Notes:      String("Updated quote"),
		LineItems: []CreateInvoiceLineParams{
			{Description: "Consulting"},
		},
	})
	if err != nil {
		t.Fatalf("updating quote: %v", err)
	}
}

func TestDocumentsUploadUsesMultipartRequest(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Helper()

		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/documents" {
			t.Fatalf("expected /documents path, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("expected authorization header, got %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("x-organization-id") != "org_123" {
			t.Fatalf("expected organization header, got %q", r.Header.Get("x-organization-id"))
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data; boundary=") {
			t.Fatalf("expected multipart content type, got %q", r.Header.Get("Content-Type"))
		}

		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parsing multipart form: %v", err)
		}
		if got := r.FormValue("name"); got != "Quarterly report" {
			t.Fatalf("expected name field, got %q", got)
		}
		if got := r.FormValue("entityType"); got != "invoice" {
			t.Fatalf("expected entityType field, got %q", got)
		}
		if got := r.FormValue("entityId"); got != "inv_123" {
			t.Fatalf("expected entityId field, got %q", got)
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("reading uploaded file: %v", err)
		}
		defer file.Close()

		if header.Filename != "report.pdf" {
			t.Fatalf("expected uploaded filename, got %q", header.Filename)
		}
		if header.Header.Get("Content-Type") != "application/pdf" {
			t.Fatalf("expected uploaded content type, got %q", header.Header.Get("Content-Type"))
		}

		body, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("reading uploaded file contents: %v", err)
		}
		if string(body) != "pdf-bytes" {
			t.Fatalf("expected uploaded body, got %q", string(body))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"document":{"id":"doc_123","fileName":"report.pdf"}}`)
	})

	_, err := client.Documents.Upload(context.Background(), &UploadDocumentParams{
		File:        bytes.NewBufferString("pdf-bytes"),
		FileName:    "report.pdf",
		Name:        String("Quarterly report"),
		ContentType: String("application/pdf"),
		EntityType:  String("invoice"),
		EntityID:    String("inv_123"),
	})
	if err != nil {
		t.Fatalf("uploading document: %v", err)
	}
}
