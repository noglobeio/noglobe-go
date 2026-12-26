package noglobe

import (
	"bufio"
	"bytes"
	"context"
	"encoding/pem"
	"fmt"
	"go/format"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// The tests in this file read the examples out of README.md and docs/wiki and
// run them, so that the documentation stays true.

const samplePDF = "%PDF-1.4\n% only for tests\n"

// program is one example: the files of a package and how it is run.
type program struct {
	page   string
	name   string
	files  map[string]string // name: content
	rights []string          // named in the text above it
	runs   []run
}

type run struct {
	command string // the arguments, or a whole command that begins with curl
	want    string // what the page says it prints; … stands for anything
}

func (p *program) has(text string) bool {
	return strings.Contains(strings.Join(mapValues(p.files), "\n"), text)
}

func mapValues(m map[string]string) (list []string) {
	for _, v := range m {
		list = append(list, v)
	}
	return list
}

func pages(t *testing.T) []string {
	t.Helper()
	wiki, err := filepath.Glob("docs/wiki/*.md")
	if err != nil || len(wiki) == 0 {
		t.Skip("the documentation is not here")
	}
	return append([]string{"README.md"}, wiki...)
}

func readText(t *testing.T, name string) string {
	t.Helper()
	return string(must[[]byte](t)(os.ReadFile(name)))
}

var (
	codeBlock = regexp.MustCompile("(?ms)^( *)```(\\w*)\n(.*?)^ *```$")
	fileName  = regexp.MustCompile(`^// (\w+\.go)\n`)
	goPackage = regexp.MustCompile(`(?m)^package (\w+)`)
	right     = regexp.MustCompile("`((?:s3|iam|admin):[A-Z]\\w+)`")
	signature = regexp.MustCompile(`(?m)^\w+\(.* error\)?$`)
)

// programs returns the examples of a page. A file belongs to the program before
// it, unless that is another package or has a file of this name already.
func programs(page, text string) []*program {
	var all []*program
	var p *program
	before, end := "", 0
	for _, m := range codeBlock.FindAllStringSubmatchIndex(text, -1) {
		indent, language, code := text[m[2]:m[3]], text[m[4]:m[5]], text[m[6]:m[7]]
		code = strings.TrimPrefix(strings.ReplaceAll("\n"+code, "\n"+indent, "\n"), "\n")
		switch {
		case language == "go":
			name := "main.go"
			if f := fileName.FindStringSubmatch(code); f != nil {
				name = f[1]
			}
			same := p != nil && p.files[name] == ""
			if same {
				for _, other := range p.files {
					same = goPackage.FindString(other) == goPackage.FindString(code)
				}
			}
			if !same {
				p = &program{page: page, files: map[string]string{}}
				p.name = fmt.Sprintf("%s-%d", strings.ToLower(strings.TrimSuffix(filepath.Base(page), ".md")), len(all)+1)
				all = append(all, p)
				for _, r := range right.FindAllStringSubmatch(text[end:m[0]], -1) {
					p.rights = append(p.rights, r[1])
				}
			}
			p.files[name] = code
		case p == nil:
		case language == "sh" && strings.HasPrefix(code, "go run ."):
			p.runs = append(p.runs, run{command: strings.TrimSpace(strings.TrimPrefix(code, "go run ."))})
		case language == "sh" && strings.HasPrefix(code, "curl "):
			p.runs = append(p.runs, run{command: code})
		case language == "text" && (before == "go" || before == "sh") && !signature.MatchString(code):
			if len(p.runs) == 0 {
				p.runs = []run{{}}
			}
			p.runs[len(p.runs)-1].want += code
		}
		before, end = language, m[1]
	}
	return all
}

func TestDocumentationLinks(t *testing.T) {
	const home = "https://github.com/noglobeio/noglobe-go/blob/main/"
	link := regexp.MustCompile(`\]\(([^)\s]+)\)`)
	heading := regexp.MustCompile(`(?m)^#+ (.+)$`)
	notInAnchor := regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	anchors := map[string]map[string]bool{}
	for _, page := range pages(t) {
		anchors[page] = map[string]bool{"": true}
		for _, h := range heading.FindAllStringSubmatch(codeBlock.ReplaceAllString(readText(t, page), ""), -1) {
			a := strings.ReplaceAll(notInAnchor.ReplaceAllString(strings.ToLower(h[1]), ""), " ", "-")
			if anchors[page][a] {
				t.Errorf("%s has the heading %q twice", page, h[1])
			}
			anchors[page][a] = true
		}
	}
	for page := range anchors {
		for _, l := range link.FindAllStringSubmatch(codeBlock.ReplaceAllString(readText(t, page), ""), -1) {
			to, isHome := strings.CutPrefix(l[1], home)
			if !isHome && strings.Contains(to, "://") {
				continue
			}
			if page == "README.md" && !isHome && !strings.HasPrefix(to, "#") {
				t.Errorf("%s: %s is relative", page, to)
			}
			to, anchor, _ := strings.Cut(to, "#")
			switch {
			case to == "":
				to = page
			case !isHome:
				to = filepath.Join(filepath.Dir(page), to)
			}
			if _, err := os.Stat(to); err != nil {
				t.Errorf("%s: there is no %s", page, l[1])
			} else if strings.HasSuffix(to, ".md") && !anchors[to][anchor] {
				t.Errorf("%s: there is no heading for %s", page, l[1])
			}
		}
	}
}

func TestDocumentationIsComplete(t *testing.T) {
	pages(t)
	files, links := readText(t, "docs/wiki/Files.md"), readText(t, "docs/wiki/Links.md")
	for part, text := range map[any]string{
		&Client{}: files + links, &Admin{}: readText(t, "docs/wiki/Administration.md"),
		&Config{}: readText(t, "docs/wiki/Configuration.md"), &UploadOptions{}: files, &UploadResult{}: files, &Info{}: files,
		&Object{}: files, &LinkOptions{}: links, &Error{}: readText(t, "docs/wiki/Errors-and-retries.md"),
	} {
		of := reflect.TypeOf(part)
		var names []string
		for i := range of.NumMethod() {
			names = append(names, of.Method(i).Name)
		}
		for i := range of.Elem().NumField() {
			if f := of.Elem().Field(i); f.IsExported() {
				names = append(names, f.Name)
			}
		}
		for _, name := range names {
			if name != "String" && name != "GoString" && name != "Format" && name != "Error" &&
				!regexp.MustCompile("(^|[^A-Za-z])"+name+"[^A-Za-z]").MatchString(text) {
				t.Errorf("%v: %s is not described", of, name)
			}
		}
	}
}

// writePrograms puts all examples into a module that uses this folder.
func writePrograms(t *testing.T, all []*program, change func(p *program, text string) string) string {
	t.Helper()
	dir, here := t.TempDir(), must[string](t)(filepath.Abs("."))
	module := "module examples\n\ngo 1.23\n\nrequire github.com/noglobeio/noglobe-go v0.0.0\n\nreplace github.com/noglobeio/noglobe-go => " + here + "\n"
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", module)
	for _, p := range all {
		if err := os.Mkdir(filepath.Join(dir, p.name), 0o700); err != nil {
			t.Fatal(err)
		}
		write(p.name+"/statement.pdf", samplePDF)
		for name, code := range p.files {
			write(p.name+"/"+name, change(p, code))
		}
	}
	return dir
}

func command(t *testing.T, dir, name string, arguments ...string) {
	t.Helper()
	c := exec.Command(name, arguments...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, arguments, err, out)
	}
}

func allPrograms(t *testing.T) (all []*program) {
	t.Helper()
	for _, page := range pages(t) {
		all = append(all, programs(page, readText(t, page))...)
	}
	return all
}

func TestExamplesCompile(t *testing.T) {
	all := allPrograms(t)
	for _, p := range all {
		for name, code := range p.files {
			if nice, err := format.Source([]byte(code)); err != nil || string(nice) != code {
				t.Errorf("%s: %s is not formatted by gofmt: %v", p.page, name, err)
			}
		}
	}
	dir := writePrograms(t, all, func(_ *program, text string) string { return text })
	command(t, dir, "go", "vet", "./...")
	command(t, dir, "go", "test", "./...")
}

func TestExamplesRun(t *testing.T) {
	config := serverConfig(t)
	admin, client := must[*Admin](t)(NewAdmin(config)), must[*Client](t)(NewClient(config))
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const bucket = "statements"
	empty := func() {
		for o, err := range client.List(ctx, bucket, "") {
			if isError(err, 404, "NoSuchBucket") {
				return
			}
			ok(err)
			ok(client.Delete(ctx, bucket, o.Key))
		}
		ok(admin.DeleteBucket(ctx, bucket))
	}
	create := func() { ok(admin.CreateBucket(ctx, CreateBucketRequest{Name: bucket})) }
	defer empty()

	// Keys belong to users, because a key cannot make keys for its own user.
	for user, may := range map[string]string{"docs-application": "ReadWrite", "docs-administrator": "ConsoleAdmin"} {
		ok(admin.CreateUser(ctx, CreateUserRequest{Name: user, Policies: []string{may}}))
		defer func() { ok(admin.DeleteUser(ctx, user)) }()
	}
	key := func(user, document string) *NewAccessKey {
		return must[*NewAccessKey](t)(admin.CreateAccessKey(ctx, user, CreateAccessKeyRequest{Policy: &document}))
	}

	// What the examples meet instead of the invented addresses.
	server := must[*url.URL](t)(url.Parse(config.Endpoint))
	public := "http://localhost:" + server.Port()
	reports := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, samplePDF) }))
	defer reports.Close()
	secure := httptest.NewTLSServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.Out.URL.Scheme, r.Out.URL.Host = "http", server.Host
	}})
	defer secure.Close()
	authority := filepath.Join(t.TempDir(), "ca.pem")
	ok(os.WriteFile(authority, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: secure.Certificate().Raw}), 0o600))
	var viaProxy sync.Map
	proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) { viaProxy.Store(r.In.URL.String(), true) }})
	defer proxy.Close()
	mails, mailServer := mailbox(t)
	free := must[net.Listener](t)(net.Listen("tcp", "127.0.0.1:0"))
	service := fmt.Sprintf("localhost:%d", free.Addr().(*net.TCPAddr).Port)
	free.Close()

	change := func(p *program, text string) string {
		address := public
		if p.has("company-ca.pem") {
			address = secure.URL
		}
		return strings.NewReplacer("https://files.example.com", address, "http://10.0.0.5:9000", config.Endpoint,
			"https://reports.example.com", reports.URL, "http://proxy.example.com:3128", proxy.URL,
			"/etc/ssl/company-ca.pem", authority, "localhost:8080", service).Replace(text)
	}
	all := allPrograms(t)
	dir := writePrograms(t, all, change)
	ok(os.Mkdir(filepath.Join(dir, "bin"), 0o700))
	command(t, dir, "go", "build", "-o", "bin/", "./...")

	// The boxes under "Connect an application" that the page tells to tick.
	rights := map[string][]string{
		"docs/wiki/Home.md":                         {"s3:PutObject", "s3:GetObject"},
		"docs/wiki/Getting-started.md":              {"s3:PutObject", "s3:GetObject"},
		"docs/wiki/Links.md":                        {"s3:PutObject", "s3:GetObject", "s3:DeleteObject"},
		"docs/wiki/Send-a-file-to-a-customer.md":    {"s3:PutObject", "s3:GetObject", "s3:ListBucket"},
		"docs/wiki/Files.md, the rest of the pages": {"s3:PutObject", "s3:GetObject", "s3:ListBucket", "s3:DeleteObject"},
	}
	jsonPolicy := regexp.MustCompile("(?s)```json\n(.*?)```")
	page, checked := "", 0
	for _, p := range all {
		if p.files["main.go"] == "" {
			continue // a package with tests, see TestExamplesCompile
		}
		if p.page != page {
			page = p.page
			empty()
			create()
			if page == "docs/wiki/Errors-and-retries.md" {
				must[*UploadResult](t)(client.Upload(ctx, bucket, "2026/12/customer-1842.pdf", strings.NewReader("x"), 1, nil))
			}
		}
		if p.has("admin.CreateBucket(") {
			empty()
		}

		written := ""
		if m := jsonPolicy.FindStringSubmatch(readText(t, page)); m != nil {
			written = m[1]
		}
		var k *NewAccessKey
		switch {
		case len(p.rights) > 0 && p.has("NewAdmin("):
			k = key("docs-administrator", policyOf(p.rights, "*"))
		case p.has("NewAdmin(") && strings.Contains(written, "iam:") && p.has("CreateBucket"):
			k = key("docs-administrator", written)
		case p.has("NewAdmin("):
			k = key("docs-administrator", policyOf([]string{"s3:*", "iam:*", "admin:*"}, "*"))
		case strings.Contains(written, "s3:") && !strings.Contains(written, "iam:"):
			k = key("docs-application", written)
		default:
			r := rights[page]
			if r == nil {
				r = rights["docs/wiki/Files.md, the rest of the pages"]
			}
			k = key("docs-application", policyOf(r, "arn:aws:s3:::statements", "arn:aws:s3:::statements/*"))
		}
		if p.has("k.ExpiresAt") {
			must[*NewAccessKey](t)(admin.CreateAccessKey(ctx, "statement-mailer", CreateAccessKeyRequest{
				Description: Ptr("an old key"), ExpiresInDays: Ptr(int64(7)),
			}))
		}
		e := runner{p: p, dir: filepath.Join(dir, p.name), binary: filepath.Join(dir, "bin", p.name), service: service}
		e.environment = append(os.Environ(), "NOGLOBE_ACCESS_KEY="+k.AccessKeyID, "NOGLOBE_SECRET_KEY="+k.SecretKey,
			"MAIL_SERVER="+mailServer, "SERVICE_TOKEN=only-for-this-test")
		if p.has("SetAccessKeyStatus") {
			old := key("docs-application", policyOf([]string{"s3:GetObject"}, "*"))
			p.runs[0].command = old.AccessKeyID
			defer func() {
				gone := must[*Client](t)(NewClient(Config{Endpoint: config.Endpoint, AccessKey: old.AccessKeyID, SecretKey: old.SecretKey}))
				if _, err := gone.Download(ctx, bucket, "x"); !isError(err, 403, "AccessDenied") {
					t.Errorf("the key that was switched off: %v", err)
				}
			}()
		}
		e.replace = strings.NewReplacer(public, "https://files.example.com", secure.URL, "https://files.example.com")
		t.Run(p.name, func(t *testing.T) { e.run(t, change) })

		for ; checked < len(mails()); checked++ {
			link := regexp.MustCompile(`http://\S+`).FindString(mails()[checked])
			if a, text := fetch(t, "GET", link, ""); a.StatusCode != 200 || !strings.HasPrefix(text, "%PDF-1.4") {
				t.Errorf("the link in the mail: %s\n%s", a.Status, mails()[checked])
			}
		}
	}

	if checked != 2 {
		t.Errorf("%d mails were sent", checked)
	}
	seen := 0
	viaProxy.Range(func(any, any) bool { seen++; return true })
	if seen == 0 {
		t.Error("nothing went through the proxy")
	}
	ok(admin.DeleteUser(ctx, "statement-mailer"))
	ok(admin.DeletePolicy(ctx, "statement-files"))
	ok(admin.DeleteUser(ctx, "billing"))
}

func policyOf(actions []string, resources ...string) string {
	return fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["%s"],"Resource":["%s"]}]}`,
		strings.Join(actions, `","`), strings.Join(resources, `","`))
}

type runner struct {
	p                    *program
	dir, binary, service string
	environment          []string
	replace              *strings.Replacer
}

func (e runner) run(t *testing.T, change func(*program, string) string) {
	short, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	prepare := func(name string, arguments ...string) *exec.Cmd {
		c := exec.CommandContext(short, name, arguments...)
		c.Dir, c.Env = e.dir, e.environment
		return c
	}
	if e.p.has("ListenAndServe") {
		c := prepare(e.binary)
		var log bytes.Buffer
		c.Stderr = &log
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
		for {
			if conn, err := net.Dial("tcp", e.service); err == nil {
				conn.Close()
				break
			}
			if short.Err() != nil {
				t.Fatalf("the service does not start: %s", &log)
			}
			time.Sleep(20 * time.Millisecond)
		}
		if e.p.has("/upload-link") {
			e.sendFromPage(t)
		}
	} else if len(e.p.runs) == 0 {
		e.p.runs = []run{{}}
	}
	for _, r := range e.p.runs {
		c := prepare(e.binary, strings.Fields(r.command)...)
		if strings.HasPrefix(r.command, "curl ") {
			c = prepare("sh", "-c", change(e.p, r.command))
		}
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		got := e.replace.Replace(string(out))
		want := strings.ReplaceAll(regexp.QuoteMeta(r.want), "…", ".*")
		if r.want != "" && !regexp.MustCompile("^"+want+"$").MatchString(got) {
			t.Errorf("%s prints\n%s\nand the page says\n%s", e.p.page, got, r.want)
		}
	}
}

// sendFromPage does what the script of the page does in a browser, with the
// question that a browser asks first.
func (e runner) sendFromPage(t *testing.T) {
	if a, text := fetch(t, "GET", "http://"+e.service+"/", ""); a.StatusCode != 200 || !strings.Contains(text, "<script>") {
		t.Error(a.Status, text)
	}
	_, link := fetch(t, "POST", "http://"+e.service+"/upload-link", "")
	for _, method := range []string{"OPTIONS", "PUT"} {
		r := must[*http.Request](t)(http.NewRequest(method, link, strings.NewReader("")))
		r.Header.Set("Origin", "http://"+e.service)
		if method == "OPTIONS" {
			r.Header.Set("Access-Control-Request-Method", "PUT")
			r.Header.Set("Access-Control-Request-Headers", "content-type")
		}
		a := must[*http.Response](t)(http.DefaultClient.Do(r))
		a.Body.Close()
		if a.StatusCode != 200 || a.Header.Get("Access-Control-Allow-Origin") == "" {
			t.Error(method, a.Status, a.Header)
		}
	}
}

// mailbox is a mail server. It returns the mails that came so far.
func mailbox(t *testing.T) (func() []string, string) {
	l := must[net.Listener](t)(net.Listen("tcp", "127.0.0.1:0"))
	t.Cleanup(func() { l.Close() })
	var mu sync.Mutex
	var mails []string
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			r := bufio.NewReader(c)
			fmt.Fprint(c, "220 test\r\n")
			for {
				line, err := r.ReadString('\n')
				if err != nil || strings.HasPrefix(line, "QUIT") {
					fmt.Fprint(c, "221 bye\r\n")
					break
				}
				if strings.HasPrefix(line, "DATA") {
					fmt.Fprint(c, "354 go on\r\n")
					mail := ""
					for line != ".\r\n" && err == nil {
						line, err = r.ReadString('\n')
						mail += line
					}
					mu.Lock()
					mails = append(mails, mail)
					mu.Unlock()
				}
				fmt.Fprint(c, "250 ok\r\n")
			}
			c.Close()
		}
	}()
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return mails
	}, l.Addr().String()
}
