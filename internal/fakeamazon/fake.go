// Package fakeamazon implements a small in-process imitation of the private
// Amazon Photos endpoints Homeward uses. It powers development and tests and
// is never compiled into the production server.
package fakeamazon

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
)

// Options configures the synthetic library.
type Options struct {
	AppID        string
	OwnerID      string
	Count        int
	Seed         int64
	PhotoMin     int
	PhotoMax     int
	VideoMin     int
	VideoMax     int
	ChunkDelay   time.Duration
	DownloadFail int // number of initial downloads that return FailStatus
	FailStatus   int
	// NoMD5Every omits the remote MD5 digest for every Nth generated node
	// (1-based). Zero keeps MD5 on every node.
	NoMD5Every int
	// WithMetadata adds synthetic folders, albums, descriptions, and favorites.
	WithMetadata bool
}

type record struct {
	node    amazon.Node
	content []byte
}

type fakeAlbum struct {
	node    amazon.Node
	itemIDs []string
}

// Server serves the fake Amazon API and download endpoints.
type Server struct {
	opts Options

	mu            sync.Mutex
	records       map[string]*record
	ordered       []*record
	downloadFails int
	failStatus    int
	downloadCalls int
	unauthorized  bool
	folders       []amazon.Node
	albums        []fakeAlbum
}

// New builds a fake library.
func New(opts Options) *Server {
	if opts.AppID == "" {
		opts.AppID = "demo-app-id"
	}
	if opts.OwnerID == "" {
		opts.OwnerID = "owner-demo"
	}
	if opts.Count <= 0 {
		opts.Count = 164
	}
	if opts.Seed == 0 {
		opts.Seed = 20261227
	}
	if opts.PhotoMin <= 0 {
		opts.PhotoMin = 60_000
	}
	if opts.PhotoMax <= 0 {
		opts.PhotoMax = 260_000
	}
	if opts.PhotoMax < opts.PhotoMin {
		opts.PhotoMax = opts.PhotoMin
	}
	if opts.VideoMin <= 0 {
		opts.VideoMin = 700_000
	}
	if opts.VideoMax <= 0 {
		opts.VideoMax = 2_200_000
	}
	if opts.VideoMax < opts.VideoMin {
		opts.VideoMax = opts.VideoMin
	}
	s := &Server{
		opts:          opts,
		records:       make(map[string]*record),
		downloadFails: opts.DownloadFail,
		failStatus:    opts.FailStatus,
	}
	s.generate()
	return s
}

func (s *Server) generate() {
	rng := rand.New(rand.NewSource(s.opts.Seed))
	now := time.Now().UTC().Truncate(time.Second)
	years := []int{2016, 2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024, 2025, 2026}
	weights := []int{3, 4, 6, 8, 10, 13, 16, 19, 22, 25, 28}
	totalWeight := 0
	for _, w := range weights {
		totalWeight += w
	}
	lastPhoto := (*record)(nil)
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	idAlphabet := alphabet[:62]

	for i := 0; i < s.opts.Count; i++ {
		pick := rng.Intn(totalWeight)
		year := years[len(years)-1]
		for yi, w := range weights {
			if pick < w {
				year = years[yi]
				break
			}
			pick -= w
		}
		month := rng.Intn(12)
		if year == now.Year() && month > int(now.Month())-1 {
			month = int(now.Month()) - 1
			if month < 0 {
				month = 0
			}
		}
		day := 1 + rng.Intn(27)
		hour, minute, second := rng.Intn(24), rng.Intn(60), rng.Intn(60)
		taken := time.Date(year, time.Month(month+1), day, hour, minute, second, 0, time.UTC)
		if taken.After(now) {
			taken = now.Add(-time.Duration(rng.Intn(72)+1) * time.Hour).Truncate(time.Second)
		}
		created := taken.Add(time.Duration(rng.Intn(72)+1) * time.Hour)
		if created.After(now) {
			created = now
		}

		isVideo := rng.Intn(100) < 14
		name, contentType := photoName(rng, taken)
		size := s.opts.PhotoMin + rng.Intn(s.opts.PhotoMax-s.opts.PhotoMin+1)
		if isVideo {
			name, contentType = videoName(rng, taken)
			size = s.opts.VideoMin + rng.Intn(s.opts.VideoMax-s.opts.VideoMin+1)
		}

		// Deliberately create a same-day, same-name pair now and then so the
		// archive's collision handling is exercised.
		if lastPhoto != nil && i%41 == 40 && !isVideo {
			name = lastPhoto.node.Name
			taken = *lastPhoto.contentDate()
			created = taken.Add(2 * time.Hour)
			contentType = lastPhoto.node.ContentProperties.ContentType
		}

		id := randomID(rng, idAlphabet, 22)
		for _, exists := s.records[id]; exists; _, exists = s.records[id] {
			id = randomID(rng, idAlphabet, 22)
		}
		content := make([]byte, size)
		contentRNG := rand.New(rand.NewSource(s.opts.Seed + int64(i+1)*7919))
		_, _ = contentRNG.Read(content)
		sum := md5.Sum(content)

		n := amazon.Node{ID: id, Name: name, Kind: "FILE", CreatedDate: formatTS(created)}
		n.ContentProperties.ContentType = contentType
		n.ContentProperties.Size = int64(size)
		if s.opts.NoMD5Every == 0 || (i+1)%s.opts.NoMD5Every != 0 {
			n.ContentProperties.MD5 = hex.EncodeToString(sum[:])
		}
		n.ContentProperties.ContentDate = formatTS(taken)
		n.ContentProperties.Extension = strings.TrimPrefix(strings.ToLower(name[strings.LastIndex(name, "."):]), ".")
		rec := &record{node: n, content: content}
		s.records[id] = rec
		s.ordered = append(s.ordered, rec)
		if !isVideo {
			lastPhoto = rec
		}
	}
	generated := append([]*record(nil), s.ordered...)
	if s.opts.WithMetadata {
		s.generateMetadata(generated)
	}
	sort.Slice(s.ordered, func(i, j int) bool {
		if s.ordered[i].node.CreatedDate == s.ordered[j].node.CreatedDate {
			return s.ordered[i].node.ID < s.ordered[j].node.ID
		}
		return s.ordered[i].node.CreatedDate < s.ordered[j].node.CreatedDate
	})
}

// generateMetadata attaches deterministic folders, albums, descriptions, and
// favorites to the generated records.
func (s *Server) generateMetadata(generated []*record) {
	const rootID = "root"
	const stamp = "2024-01-01T00:00:00.000Z"
	folder := func(id, name, parent string) amazon.Node {
		n := amazon.Node{ID: id, Name: name, Kind: "FOLDER", Status: "AVAILABLE", Parents: []string{parent}, CreatedDate: stamp, ModifiedDate: stamp}
		return n
	}
	s.folders = []amazon.Node{
		folder("folder-trips", "Trips", rootID),
		folder("folder-italy", "Italy 2024", "folder-trips"),
		folder("folder-family", "Family", rootID),
	}
	for i, rec := range generated {
		parent := rootID
		switch {
		case i < 4:
			parent = "folder-italy"
		case i < 7:
			parent = "folder-trips"
		case i < 9:
			parent = "folder-family"
		}
		rec.node.Parents = []string{parent}
		if i%3 == 0 {
			rec.node.Description = "Description for " + rec.node.Name
		}
		if i%4 == 0 {
			rec.node.Settings.Favorite = true
		}
	}
	if len(generated) == 0 {
		return
	}
	pick := func(indexes ...int) []string {
		var ids []string
		for _, i := range indexes {
			if i >= 0 && i < len(generated) {
				ids = append(ids, generated[i].node.ID)
			}
		}
		return ids
	}
	familyMembers := pick(7, 8, 9)
	if len(generated) >= 10 {
		// An album member that is not present in the catalog checks that
		// memberships survive even when they point outside the active files.
		familyMembers = append(familyMembers, "external-node")
	}
	album := func(id, name, description string, members []string) fakeAlbum {
		return fakeAlbum{
			node:    amazon.Node{ID: id, Name: name, Kind: "VISUAL_COLLECTION", Status: "AVAILABLE", Description: description, CreatedDate: stamp, ModifiedDate: stamp},
			itemIDs: members,
		}
	}
	s.albums = []fakeAlbum{
		album("album-best-2024", "Best of 2024", "Favorites from the year", pick(0, 1, 4, 7, 9)),
		album("album-italy", "Italy", "", pick(0, 1, 2, 3, 4)),
		album("album-family", "Family", "Close to home", familyMembers),
	}
}

func (r *record) contentDate() *time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05.000Z", r.node.ContentProperties.ContentDate)
	return &t
}

func formatTS(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func randomID(rng *rand.Rand, alphabet string, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(alphabet[rng.Intn(len(alphabet))])
	}
	return b.String()
}

func photoName(rng *rand.Rand, t time.Time) (string, string) {
	switch rng.Intn(5) {
	case 0:
		return fmt.Sprintf("IMG_%04d.HEIC", 1000+rng.Intn(8999)), "image/heic"
	case 1:
		return fmt.Sprintf("IMG_%04d.JPG", 1000+rng.Intn(8999)), "image/jpeg"
	case 2:
		return fmt.Sprintf("PXL_%s.jpg", t.Format("20060102_150405")), "image/jpeg"
	case 3:
		return fmt.Sprintf("DSC_%04d.JPG", 100+rng.Intn(8999)), "image/jpeg"
	default:
		return fmt.Sprintf("IMG_%04d.png", 1000+rng.Intn(8999)), "image/png"
	}
}

func videoName(rng *rand.Rand, t time.Time) (string, string) {
	switch rng.Intn(3) {
	case 0:
		return fmt.Sprintf("VID_%s.mp4", t.Format("20060102_150405")), "video/mp4"
	case 1:
		return fmt.Sprintf("PXL_%s.mp4", t.Format("20060102_150405")), "video/mp4"
	default:
		return fmt.Sprintf("_MG_%04d.MOV", 1000+rng.Intn(8999)), "video/quicktime"
	}
}

// DownloadCalls returns how many signed-download requests the fake has served.
func (s *Server) DownloadCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.downloadCalls
}

// FailNextDownloads makes the next n signed-download requests fail.
func (s *Server) FailNextDownloads(n, status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.downloadFails = n
	if status == 0 {
		status = http.StatusServiceUnavailable
	}
	s.failStatus = status
}

// SetUnauthorized makes every authenticated endpoint answer 401 until cleared.
func (s *Server) SetUnauthorized(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unauthorized = v
}

// Handler returns the fake API handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /photos/share/x", s.handleShare)
	mux.HandleFunc("GET /photos/all", s.handleAll)
	mux.HandleFunc("GET /drive/v1/nodes", s.handleNodesList)
	mux.HandleFunc("GET /drive/v1/nodes/{id}/children", s.handleNodeChildren)
	mux.HandleFunc("GET /drive/v1/search", s.handleSearch)
	mux.HandleFunc("GET /v2/download/signed/{id}", s.handleDownload)
	return mux
}

func (s *Server) handleShare(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<html><script>window.__CONFIG__={"applicationId":"%s"};</script></html>`, s.opts.AppID)
}

func (s *Server) handleAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	fmt.Fprintf(w, `<html><script>window.__CONFIG__={"downloadServiceEndpoint":"%s://%s"};</script></html>`, scheme, r.Host)
}

func (s *Server) authorized(w http.ResponseWriter, r *http.Request) bool {
	s.mu.Lock()
	forced := s.unauthorized
	s.mu.Unlock()
	if forced || !strings.Contains(r.Header.Get("Cookie"), "session-id=") || r.Header.Get("x-amzn-sessionid") == "" || r.Header.Get("x-amz-clouddrive-appid") != s.opts.AppID {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"BadAuthenticationData"}`))
		return false
	}
	return true
}

func (s *Server) handleNodesList(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	filter := r.URL.Query().Get("filters")
	switch {
	case strings.Contains(filter, "isRoot:true"):
		writeJSON(w, map[string]any{"data": []map[string]any{{"id": "root", "ownerId": s.opts.OwnerID, "kind": "FOLDER", "isRoot": true}}})
	case strings.Contains(filter, "kind:FOLDER"):
		serveNodePage(w, r, s.folders)
	case strings.Contains(filter, "kind:VISUAL_COLLECTION"):
		nodes := make([]amazon.Node, 0, len(s.albums))
		for _, album := range s.albums {
			nodes = append(nodes, album.node)
		}
		serveNodePage(w, r, nodes)
	default:
		serveNodePage(w, r, nil)
	}
}

func (s *Server) handleNodeChildren(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	id := r.PathValue("id")
	for _, album := range s.albums {
		if album.node.ID != id {
			continue
		}
		nodes := make([]amazon.Node, 0, len(album.itemIDs))
		for _, itemID := range album.itemIDs {
			if rec, ok := s.records[itemID]; ok {
				nodes = append(nodes, rec.node)
			} else {
				nodes = append(nodes, amazon.Node{ID: itemID, Name: itemID, Kind: "FILE"})
			}
		}
		serveNodePage(w, r, nodes)
		return
	}
	http.NotFound(w, r)
}

func serveNodePage(w http.ResponseWriter, r *http.Request, nodes []amazon.Node) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	total := len(nodes)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	writeJSON(w, map[string]any{"count": total, "data": nodes[offset:end]})
}

var dateRangeRE = regexp.MustCompile(`createdDate:\[(?:"([^"]+)"|(\*)) TO (?:"([^"]+)"|(\*))\]`)

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	q := r.URL.Query()
	filter := q.Get("filters")
	var start, end *time.Time
	if m := dateRangeRE.FindStringSubmatch(filter); m != nil {
		if m[1] != "" {
			t, err := parseFilterTime(m[1])
			if err != nil {
				http.Error(w, "bad start date", http.StatusBadRequest)
				return
			}
			start = &t
		}
		if m[3] != "" {
			t, err := parseFilterTime(m[3])
			if err != nil {
				http.Error(w, "bad end date", http.StatusBadRequest)
				return
			}
			end = &t
		}
	} else if strings.Contains(filter, "createdDate:") {
		http.Error(w, "unsupported date filter", http.StatusBadRequest)
		return
	}

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	s.mu.Lock()
	matched := make([]*record, 0, len(s.ordered))
	for _, rec := range s.ordered {
		t, _ := time.Parse("2006-01-02T15:04:05.000Z", rec.node.CreatedDate)
		if start != nil && t.Before(*start) {
			continue
		}
		if end != nil && t.After(*end) {
			continue
		}
		matched = append(matched, rec)
	}
	count := len(matched)
	if offset > count {
		offset = count
	}
	endIdx := offset + limit
	if endIdx > count {
		endIdx = count
	}
	page := make([]amazon.Node, 0, endIdx-offset)
	for _, rec := range matched[offset:endIdx] {
		page = append(page, rec.node)
	}
	s.mu.Unlock()

	writeJSON(w, amazon.SearchResponse{Count: count, Data: page})
}

func parseFilterTime(v string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02T15:04:05.000Z", v); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid time %q", v)
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	id := r.PathValue("id")
	s.mu.Lock()
	rec, ok := s.records[id]
	s.downloadCalls++
	fail := false
	failStatus := s.failStatus
	if s.downloadFails > 0 {
		s.downloadFails--
		fail = true
	}
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	if fail {
		http.Error(w, "simulated Amazon failure", failStatus)
		return
	}

	data := rec.content
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Accept-Ranges", "bytes")

	rangeHeader := r.Header.Get("Range")
	start := 0
	partial := false
	if strings.HasPrefix(rangeHeader, "bytes=") && strings.HasSuffix(rangeHeader, "-") {
		if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(rangeHeader, "bytes="), "-")); err == nil {
			if n < len(data) {
				start = n
				partial = true
			} else {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(data)))
				http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
				return
			}
		}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)-start))
	if partial {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(data)-1, len(data)))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if r.Method == http.MethodHead {
		return
	}

	chunk := 64 << 10
	for pos := start; pos < len(data); pos += chunk {
		end := pos + chunk
		if end > len(data) {
			end = len(data)
		}
		if _, err := w.Write(data[pos:end]); err != nil {
			return
		}
		if s.opts.ChunkDelay > 0 {
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			select {
			case <-time.After(s.opts.ChunkDelay):
			case <-r.Context().Done():
				return
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
