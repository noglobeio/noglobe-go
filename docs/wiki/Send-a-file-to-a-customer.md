# Send a file to a customer

A company makes a statement for each customer every month. The customer gets a mail with a link, opens the PDF
without an account, and after a while both the link and the file are gone.

This page has two complete programs that use only the standard library and noglobe:

- [A job](#a-job) that makes the PDFs, stores them and sends the mails, for example once a month
- [A web service](#a-web-service) that receives finished PDFs from another program and answers with a link

And what to know about both: [What a link protects](#what-a-link-protects), and
[Before you use it](#before-you-use-it).

**Prepare it:** in the console make a private bucket `statements`, press **Connect an application**, and tick
**Store files**, **Read files and create links to them** and **List all files**. The job needs the last one to see
what it has sent already. [Getting started](Getting-started.md) shows this step by step.

## A job

It has three files. `main.go` has the list of the customers, in place of your database:

```go
// main.go
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

type customer struct {
	ID   string
	Name string
	Mail string
}

// In place of your database.
var customers = []customer{
	{"1842", "Anna Example", "anna@example.com"},
	{"1843", "Ben Example", "ben@example.com"},
}

func main() {
	log.SetFlags(0)
	text := flag.String("month", "", "the month of the statements, such as 2026-12")
	flag.Parse()
	month, err := time.Parse("2006-01", *text)
	if err != nil {
		log.Fatal("say the month: -month 2026-12")
	}

	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	failed := false
	for _, c := range customers {
		if err := send(context.Background(), storage, c, month); err != nil {
			log.Printf("customer %s: %v", c.ID, err)
			failed = true // go on with the others
		}
	}
	if failed {
		os.Exit(1)
	}
}
```

`send.go` does the work for one customer:

```go
// send.go
package main

import (
	"bytes"
	"context"
	"fmt"
	"net/smtp"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

const (
	bucket  = "statements"
	day     = 24 * time.Hour
	keep    = 90 * day // then the server deletes the file
	canOpen = 30 * day // then the link ends
)

func send(ctx context.Context, storage *noglobe.Client, c customer, month time.Time) error {
	key := fmt.Sprintf("%s/customer-%s.pdf", month.Format("2006/01"), c.ID)

	// An empty file "sent/…" says that the mail is out.
	mark := "sent/" + key
	done, err := storage.Exists(ctx, bucket, mark)
	if err != nil {
		return err
	}
	if done {
		fmt.Printf("customer %s: sent before\n", c.ID)
		return nil
	}

	pdf := statementPDF(c.Name, month)
	_, err = storage.Upload(ctx, bucket, key, bytes.NewReader(pdf), int64(len(pdf)),
		&noglobe.UploadOptions{ExpiresIn: keep})
	if err != nil {
		return err
	}
	link, err := storage.CreateLink(bucket, key, canOpen,
		&noglobe.LinkOptions{DownloadAs: "Statement " + month.Format("January 2006") + ".pdf"})
	if err != nil {
		return err
	}
	if err := sendMail(c, month, link); err != nil {
		return err
	}

	_, err = storage.Upload(ctx, bucket, mark, nil, 0, &noglobe.UploadOptions{ExpiresIn: keep})
	if err != nil {
		return fmt.Errorf("the mail is out, but this is not noted: %w", err)
	}
	fmt.Printf("customer %s: sent\n", c.ID)
	return nil
}

func sendMail(c customer, month time.Time, link string) error {
	const from = "billing@example.com"
	name := month.Format("January 2006")
	mail := "From: " + from + "\r\n" +
		"To: " + c.Mail + "\r\n" +
		"Subject: Your statement " + name + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"\r\n" +
		"Hello " + c.Name + ",\r\n\r\n" +
		"your statement for " + name + " is ready. You can open it for 30 days:\r\n\r\n" +
		link + "\r\n\r\n" +
		"The link opens your statement without a password. Please do not pass it on.\r\n"
	// With a user name and a password: smtp.PlainAuth instead of nil.
	return smtp.SendMail(os.Getenv("MAIL_SERVER"), nil, from, []string{c.Mail}, []byte(mail))
}
```

`pdf.go` makes a very simple PDF, so that the example is complete. Use the PDF library that you know instead:

```go
// pdf.go
package main

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// statementPDF returns a page with two lines of text. It knows only Latin letters.
func statementPDF(name string, month time.Time) []byte {
	escape := strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace
	text := fmt.Sprintf("BT /F1 18 Tf 72 760 Td (Statement %s) Tj 0 -30 Td (%s) Tj ET",
		month.Format("January 2006"), escape(name))
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(text), text),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}

	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	starts := make([]int, len(objects))
	for i, object := range objects {
		starts[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	table := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, start := range starts {
		fmt.Fprintf(&b, "%010d 00000 n \n", start)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, table)
	return b.Bytes()
}
```

The job needs the key and the address of your mail server:

```sh
export NOGLOBE_ACCESS_KEY=NK...
export NOGLOBE_SECRET_KEY=...
export MAIL_SERVER=mail.example.com:25
```

```sh
go run . -month 2026-12
```

```text
customer 1842: sent
customer 1843: sent
```

### Run it twice

A job stops in the middle sooner or later, and then somebody starts it again. This one can be started as often
as you like:

```sh
go run . -month 2026-12
```

```text
customer 1842: sent before
customer 1843: sent before
```

- The key of a file is made from the month and the customer, so storing it again replaces the same file.
- The mark `sent/…` is written after the mail is out. If the job stops exactly between the two, this customer
  gets the mail twice the next time. The other order would be worse: a mail that is never sent.
- If one customer fails, the others still get their mail, and the exit status 1 tells your scheduler.
- The mark ends after 90 days too. If you keep a database anyway, note it there instead.
- Do not start the job twice at the same time: both would find no mark and send the mail.

The library tries broken connections and an overloaded server again by itself, see
[Errors and retries](Errors-and-retries.md). What still fails is printed, and the next start does the rest.

To send a customer a new link, make one with `CreateLink`: the file is there for 90 days.

## A web service

Here another program makes the PDF, for example the accounting, and sends it over HTTP. The service stores it
without keeping it in memory, and answers with a link:

```go
// main.go
package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/noglobeio/noglobe-go"
)

const (
	bucket  = "statements"
	day     = 24 * time.Hour
	largest = 20 << 20 // bytes
)

var (
	months = regexp.MustCompile(`^20[0-9]{2}-(0[1-9]|1[0-2])$`)
	digits = regexp.MustCompile(`^[0-9]{1,10}$`)
)

type service struct {
	storage *noglobe.Client
	token   string // the other program sends it as "Authorization: Bearer …"
}

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	s := &service{storage, os.Getenv("SERVICE_TOKEN")}
	if s.token == "" {
		log.Fatal("SERVICE_TOKEN is not set")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /statements/{month}/{customer}", s.receive)
	mux.HandleFunc("GET /statements/{month}/{customer}", s.open)
	server := &http.Server{Addr: "localhost:8080", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

// receive stores a PDF for 90 days and answers with a link for 30.
func (s *service) receive(w http.ResponseWriter, r *http.Request) {
	key, ok := s.check(w, r)
	if !ok {
		return
	}
	if r.Header.Get("Content-Type") != "application/pdf" {
		http.Error(w, "only application/pdf", http.StatusUnsupportedMediaType)
		return
	}
	if r.ContentLength < 0 {
		http.Error(w, "Content-Length is missing", http.StatusLengthRequired)
		return
	}
	if r.ContentLength > largest {
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		return
	}

	_, err := s.storage.Upload(r.Context(), bucket, key, r.Body, r.ContentLength,
		&noglobe.UploadOptions{ExpiresIn: 90 * day})
	if err != nil {
		fail(w, err)
		return
	}
	link, err := s.storage.CreateLink(bucket, key, 30*day,
		&noglobe.LinkOptions{DownloadAs: "Statement " + r.PathValue("month") + ".pdf"})
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"link": link})
}

// open sends a browser to a link that works for five minutes.
func (s *service) open(w http.ResponseWriter, r *http.Request) {
	key, ok := s.check(w, r)
	if !ok {
		return
	}
	if _, err := s.storage.GetInfo(r.Context(), bucket, key); err != nil {
		fail(w, err)
		return
	}
	link, err := s.storage.CreateLink(bucket, key, 5*time.Minute, nil)
	if err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, link, http.StatusSeeOther)
}

// check finds out who asks, and returns the key of the file. On a web site this
// is the place to look whether the customer is signed in and asks for an own file.
func (s *service) check(w http.ResponseWriter, r *http.Request) (key string, ok bool) {
	given := []byte(r.Header.Get("Authorization"))
	if subtle.ConstantTimeCompare(given, []byte("Bearer "+s.token)) != 1 {
		http.Error(w, "not allowed", http.StatusUnauthorized)
		return "", false
	}
	month, customer := r.PathValue("month"), r.PathValue("customer")
	if !months.MatchString(month) || !digits.MatchString(customer) {
		http.Error(w, "not found", http.StatusNotFound)
		return "", false
	}
	return month[:4] + "/" + month[5:] + "/customer-" + customer + ".pdf", true
}

// fail writes the reason into the log and tells the caller only what helps.
func fail(w http.ResponseWriter, err error) {
	var refused *noglobe.Error
	if errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if refused != nil {
		log.Printf("storage: %v, request %s", err, refused.RequestID)
	} else {
		log.Printf("storage: %v", err)
	}
	http.Error(w, "try again later", http.StatusBadGateway)
}
```

Start it with the variables from above and a token of your choice, `export SERVICE_TOKEN=...`. In another
terminal, send a PDF:

```sh
curl -s -T statement.pdf -H "Content-Type: application/pdf" \
  -H "Authorization: Bearer $SERVICE_TOKEN" http://localhost:8080/statements/2026-12/1842
```

```text
{"link":"https://files.example.com/statements/2026/12/customer-1842.pdf?…"}
```

And open it again, through a link that ends after five minutes:

```sh
curl -s -o /dev/null -w "%{http_code}\n" -L \
  -H "Authorization: Bearer $SERVICE_TOKEN" http://localhost:8080/statements/2026-12/1842
```

```text
200
```

- `receive` needs no check for a second request: the same month and customer give the same key, so the PDF is
  replaced by the same PDF.
- The body of the request can be read only once, so the library does not try this upload again by itself. The
  service answers 502, and the other program sends the PDF once more.
- `open` is the way for very sensitive files: the customer signs in to your web site, and nobody can use the
  link from the address bar an hour later.
- Run it behind a server with HTTPS: the token must not travel in the clear.

## What a link protects

The bucket is private, and a link opens one file only. But **whoever has the link can open the file**: the
customer, and everybody to whom the mail is forwarded. There is no password and no sign-in behind it. Decide
whether this is right for your documents:

| | A link in the mail | A sign-in in your application, then a short link |
|---|---|---|
| The customer needs | nothing | an account with you |
| A forwarded mail | opens the file | opens your sign-in page |
| Good for | invoices, tickets, statements without much detail | health, salaries, everything that would do harm |

The link shows the bucket and the key of the file. So the key has the number of the customer, never a name or a
mail address. More: [What a link protects, and what not](Links.md#what-a-link-protects-and-what-not).

If a mail went to the wrong person, delete the file: its links end at once.

## Before you use it

- Give the application a key that can only use this bucket, and keep the secret key out of the code.
- Make the time of the link as short as your customers accept. The file has to stay at least as long.
- If the server has an internal address for your application, set
  [`PublicEndpoint`](Links.md#another-address-for-people), or customers cannot open the links.
- Open one link yourself on a telephone that is not in your network.
- A bucket that keeps versions keeps older ones too when a statement is replaced. For this purpose, make a bucket
  without versions.
