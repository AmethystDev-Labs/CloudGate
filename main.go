package main

import (
    "bytes"
    "io"
    "log"
    "net"
    "net/http"
    "net/url"
    "os"
    "strings"
    "time"

    fhttp "github.com/bogdanfinn/fhttp"
    tls_client "github.com/bogdanfinn/tls-client"
    "github.com/bogdanfinn/tls-client/profiles"
)

var hopByHopHeaders = map[string]struct{}{
    "connection":          {},
    "keep-alive":          {},
    "proxy-authenticate":  {},
    "proxy-authorization": {},
    "te":                  {},
    "trailer":             {},
    "transfer-encoding":   {},
    "upgrade":             {},
}

func main() {
    baseURL := strings.TrimSpace(os.Getenv("BASE_URL"))
    if baseURL == "" {
        log.Fatal("BASE_URL is required, e.g. BASE_URL=https://httpbin.org")
    }

    target, err := url.Parse(baseURL)
    if err != nil || target.Scheme == "" || target.Host == "" {
        log.Fatalf("invalid BASE_URL: %q", baseURL)
    }

    opts := []tls_client.HttpClientOption{
        tls_client.WithTimeoutSeconds(60),
        tls_client.WithClientProfile(profiles.Chrome_120),
    }

    proxyURL := selectProxyURL(target)
    if proxyURL != "" {
        opts = append(opts, tls_client.WithProxyUrl(proxyURL))
    }

    client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), opts...)
    if err != nil {
        log.Fatalf("failed to create tls-client: %v", err)
    }

    listenAddr := strings.TrimSpace(os.Getenv("LISTEN_ADDR"))
    if listenAddr == "" {
        listenAddr = ":8080"
    }

    handler := &gateHandler{
        target: target,
        client: client,
    }

    srv := &http.Server{
        Addr:              listenAddr,
        Handler:           handler,
        ReadHeaderTimeout: 10 * time.Second,
    }

    log.Printf("CloudGate listening on %s", listenAddr)
    log.Printf("Forward target BASE_URL=%s", target.String())
    if proxyURL != "" {
        log.Printf("Using upstream proxy=%s", proxyURL)
    } else {
        log.Printf("No upstream proxy configured")
    }

    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server failed: %v", err)
    }
}

type gateHandler struct {
    target *url.URL
    client tls_client.HttpClient
}

func (h *gateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    outboundURL := h.target.ResolveReference(&url.URL{Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery})

    var body io.Reader
    if r.Body != nil {
        defer r.Body.Close()
        payload, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, "failed to read request body", http.StatusBadRequest)
            return
        }
        body = bytes.NewReader(payload)
    }

    outReq, err := fhttp.NewRequest(r.Method, outboundURL.String(), body)
    if err != nil {
        http.Error(w, "failed to build outbound request", http.StatusInternalServerError)
        return
    }

    copyRequestHeaders(outReq.Header, r.Header)
    outReq.Header.Set("X-Forwarded-Host", r.Host)
    outReq.Header.Set("X-Forwarded-Proto", forwardedProto(r))
    outReq.Header.Set("X-Forwarded-For", appendForwardedFor(r))
    outReq.Host = h.target.Host

    resp, err := h.client.Do(outReq)
    if err != nil {
        log.Printf("proxy error: method=%s path=%s err=%v", r.Method, r.URL.RequestURI(), err)
        http.Error(w, "Bad Gateway", http.StatusBadGateway)
        return
    }
    defer resp.Body.Close()

    copyResponseHeaders(w.Header(), resp.Header)
    w.WriteHeader(resp.StatusCode)

    if _, err := io.Copy(w, resp.Body); err != nil {
        log.Printf("response copy error: method=%s path=%s err=%v", r.Method, r.URL.RequestURI(), err)
    }
}

func copyRequestHeaders(dst fhttp.Header, src http.Header) {
    for k, vals := range src {
        if _, skip := hopByHopHeaders[strings.ToLower(k)]; skip {
            continue
        }
        if strings.EqualFold(k, "Host") {
            continue
        }
        for _, v := range vals {
            dst.Add(k, v)
        }
    }
}

func copyResponseHeaders(dst http.Header, src fhttp.Header) {
    for k, vals := range src {
        if _, skip := hopByHopHeaders[strings.ToLower(k)]; skip {
            continue
        }
        for _, v := range vals {
            dst.Add(k, v)
        }
    }
}

func forwardedProto(r *http.Request) string {
    if r.TLS != nil {
        return "https"
    }
    if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
        return proto
    }
    return "http"
}

func appendForwardedFor(r *http.Request) string {
    ip, _, err := net.SplitHostPort(r.RemoteAddr)
    if err != nil {
        ip = r.RemoteAddr
    }

    existing := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
    if existing == "" {
        return ip
    }
    return existing + ", " + ip
}

func selectProxyURL(target *url.URL) string {
    if direct := strings.TrimSpace(os.Getenv("UPSTREAM_PROXY")); direct != "" {
        return direct
    }

    probeReq := &http.Request{URL: target}
    if p, err := http.ProxyFromEnvironment(probeReq); err == nil && p != nil {
        return p.String()
    }

    return ""
}
