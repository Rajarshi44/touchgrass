package inbox

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func eml(from, subject, body string) string {
	return "From: " + from + "\r\nTo: me@example.com\r\nSubject: " + subject +
		"\r\nDate: Mon, 14 Dec 2026 10:00:00 +0530\r\nMessage-ID: <" + fmt.Sprint(len(body)) + "@x>\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + body
}

func msg(t *testing.T, raw string) Message {
	t.Helper()
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var companies = []string{"Stripe", "Acme Labs", "Razorpay", "Zeta", "Notion", "HP", "Google"}

func TestClassify(t *testing.T) {
	cases := []struct {
		name, from, subject, body string
		company, kind             string
	}{
		{"rejection via greenhouse", "Acme Labs Recruiting <no-reply@us.greenhouse-mail.io>", "Your application to Acme Labs",
			"Hi Priya,\n\nThank you for applying to the Software Engineer Intern role. After careful consideration, we have decided to move forward with other candidates whose experience more closely matches our needs.\n\nWe wish you the best in your job search.",
			"Acme Labs", KindRejection},
		{"interview from company domain", "Maya from Stripe <maya@stripe.com>", "Next steps",
			"Hi! Thanks for your interest. We'd love to schedule a call with the hiring manager. Could you share your availability for next week? You can also pick a slot at calendly.com/maya-stripe.",
			"Stripe", KindInterview},
		{"assessment", "Razorpay Careers <careers@razorpay.com>", "Online assessment for SDE Intern",
			"Congratulations on clearing the resume round. Please complete the following assessment on HackerRank within 72 hours: https://www.hackerrank.com/test/abc",
			"Razorpay", KindAssessment},
		{"offer", "People Team <people@zeta.tech>", "Offer letter — Zeta",
			"Dear Asha, we are delighted to offer you the position of Software Engineer. Please find the offer letter attached and confirm your joining date.",
			"Zeta", KindOffer},
		{"received", "Notion <no-reply@ashbyhq.com>", "Thanks for applying to Notion",
			"Thanks for applying! We have received your application for Product Engineer and will review it shortly.",
			"Notion", KindReceived},
		{"negated interview is not an invite", "Stripe <jobs@stripe.com>", "Update on your application",
			"We will not invite you to interview at this time, but unfortunately the position has been filled.",
			"Stripe", KindRejection},
		{"job alert is not a reply", "LinkedIn <jobalerts-noreply@linkedin.com>", "30 new jobs for you: Software Engineer at Google",
			"Google is hiring. Apply now. Schedule an interview prep session.",
			"Google", KindOther},
		{"unknown company still classified", "Talent <talent@unknownco.io>", "Interview invitation",
			"We would like to invite you to interview for the Backend role. Please share your availability.",
			"", KindInterview},
		{"two-letter name needs the domain", "Recruiting <jobs@hp.com>", "Interview invitation", "We would like to invite you to interview.",
			"HP", KindInterview},
		{"two-letter name in text only is ignored", "Bob <bob@randomshop.com>", "Interview invitation", "HP printers are great, we would like to invite you to interview.",
			"", KindInterview},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := msg(t, eml(c.from, c.subject, c.body))
			r := Detect(m, companies)
			if r.Company != c.company || r.Kind != c.kind {
				t.Fatalf("got company %q kind %q (evidence %q), want %q %q", r.Company, r.Kind, r.Evidence, c.company, c.kind)
			}
			if r.Kind != KindOther && r.Evidence == "" {
				t.Fatal("no evidence for a classified message")
			}
			co, kind := Classify(m, companies)
			if co != c.company || kind != c.kind {
				t.Fatal("Classify and Detect disagree")
			}
		})
	}
}

func TestCarefulReading(t *testing.T) {
	tracked := []string{"Harbor Health", "Lundsoft"}
	for _, c := range []struct{ from, name, subject, text, company, kind string }{
		{"jobs@lundsoft.example", "Lundsoft", "Your application", "Thank you for applying. If your profile is a match, someone will reach out to schedule a call.", "Lundsoft", KindReceived},
		{"ana@lundsoft.example", "Ana", "Next step", "We would like to invite you to an interview. If all goes well, you will get an offer letter in January.", "Lundsoft", KindInterview},
		{"ana@lundsoft.example", "Ana", "Hello", "If you are interested, please share your availability for a phone screen.", "Lundsoft", KindInterview},
		{"ana@lundsoft.example", "Ana", "Your application", "We have chosen to continue with another applicant and will not take your application further.", "Lundsoft", KindRejection},
		{"ana@lundsoft.example", "Ana", "Good news", "We would like to take your application further and set up a call.", "Lundsoft", KindInterview},
		{"front@hhdental.example", "Harbor Health Dental Clinic", "Your check-up", "Harbor Health Dental Clinic reminds you: call us to schedule a time.", "", KindInterview},
		{"ana@harborhealth.example", "Harbor Health", "Interview", "We would like to invite you to an interview.", "Harbor Health", KindInterview},
		{"ana@hhcareers.example", "Harbor Health Talent Team", "Interview", "We would like to invite you to an interview.", "Harbor Health", KindInterview},
	} {
		_, domain, _ := strings.Cut(c.from, "@")
		co, kind := Classify(Message{From: c.from, FromName: c.name, FromDomain: domain, Subject: c.subject, Text: c.text}, tracked)
		if co != c.company || kind != c.kind {
			t.Errorf("%q: got %q %s, want %q %s", c.text, co, kind, c.company, c.kind)
		}
	}
	old := Message{From: "ana@harborhealth.example", FromDomain: "harborhealth.example", Subject: "Interview", Text: "We would like to invite you to an interview.", Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
	late := Message{From: "x@other.example", FromDomain: "other.example", FromName: "Harbor Health", Subject: "Book", Text: "Please schedule a time.", Date: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)}
	if rs := Scan([]Message{old, late}, tracked); len(rs) != 2 {
		t.Errorf("a later mail must not hide the invitation: %+v", rs)
	}
}

func TestStatusFor(t *testing.T) {
	for k, want := range map[string]string{KindRejection: "rejected", KindInterview: "interview", KindAssessment: "interview", KindOffer: "offer", KindReceived: "applied", KindOther: ""} {
		if got := StatusFor(k); got != want {
			t.Errorf("StatusFor(%s) = %q, want %q", k, got, want)
		}
	}
}

func TestMIME(t *testing.T) {
	raw := "From: =?UTF-8?B?U3RyaXBlIFLDqWNydXRlbWVudA==?= <recruiting@stripe.com>\r\n" +
		"Subject: =?UTF-8?Q?Your_application_=E2=80=94_next_round?=\r\n" +
		"Date: Tue, 15 Dec 2026 09:00:00 +0000\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=\"b1\"\r\n\r\n" +
		"--b1\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n" +
		"We=E2=80=99d like to invite you to the next round.\r\n\r\nOn Mon, Dec 14, 2026 at 9:00 AM Me <me@example.com> wrote:\r\n> I am not interested in an offer letter\r\n" +
		"--b1\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
		"PHA+V2UmcnNxdW87ZCBsaWtlIHRvIGludml0ZSB5b3U8L3A+\r\n" +
		"--b1--\r\n"
	m := msg(t, raw)
	if m.FromName != "Stripe Récrutement" || m.FromDomain != "stripe.com" {
		t.Fatalf("from: %q %q", m.FromName, m.FromDomain)
	}
	if !strings.Contains(m.Subject, "— next round") {
		t.Fatalf("subject: %q", m.Subject)
	}
	if !strings.Contains(m.Text, "We’d like to invite you to the next round.") || strings.Contains(m.Text, "offer letter") {
		t.Fatalf("text: %q", m.Text)
	}
	if r := Detect(m, companies); r.Kind != KindInterview || r.Company != "Stripe" {
		t.Fatalf("got %+v", r)
	}
	// HTML only
	raw2 := "From: a@zeta.tech\r\nSubject: hi\r\nContent-Type: text/html; charset=iso-8859-1\r\n\r\n<html><head><style>p{}</style></head><body><p>We regret to inform you</p><p>caf\xe9</p></body></html>"
	m2 := msg(t, raw2)
	if !strings.Contains(m2.Text, "We regret to inform you") || !strings.Contains(m2.Text, "café") || strings.Contains(m2.Text, "p{}") {
		t.Fatalf("html text: %q", m2.Text)
	}
}

func TestMbox(t *testing.T) {
	box := "From MAILER-DAEMON Mon Dec 14 10:00:00 2026\n" + strings.ReplaceAll(eml("a@stripe.com", "Interview invitation", "We would like to invite you to interview.\n>From the team"), "\r\n", "\n") +
		"\nFrom MAILER-DAEMON Mon Dec 14 11:00:00 2026\n" + strings.ReplaceAll(eml("b@razorpay.com", "Update", "Unfortunately, we regret to inform you."), "\r\n", "\n")
	dir := t.TempDir()
	p := filepath.Join(dir, "Takeout.mbox")
	os.WriteFile(p, []byte(box), 0o600)
	ms, err := ReadFile(p)
	if err != nil || len(ms) != 2 {
		t.Fatalf("got %d messages, %v", len(ms), err)
	}
	rs := Scan(ms, companies)
	if len(rs) != 2 {
		t.Fatalf("scan: %+v", rs)
	}
	// .eml folder
	os.WriteFile(filepath.Join(dir, "one.eml"), []byte(eml("x@zeta.tech", "Offer letter", "We are pleased to offer you the role.")), 0o600)
	ms, err = ReadFile(dir)
	if err != nil || len(ms) != 1 {
		t.Fatalf("eml folder: %d, %v", len(ms), err)
	}
	if _, err := ParseMbox(strings.NewReader("not a mailbox")); err == nil {
		t.Fatal("want an error for a non-mbox file")
	}
}

func TestScanDedupes(t *testing.T) {
	old := msg(t, strings.Replace(eml("a@stripe.com", "Interview", "We would like to invite you to interview."), "14 Dec", "10 Dec", 1))
	newer := msg(t, eml("b@stripe.com", "Interview", "Please share your availability for a phone screen."))
	rs := Scan([]Message{old, newer}, companies)
	if len(rs) != 1 || !rs[0].Date.Equal(newer.Date) {
		t.Fatalf("got %+v", rs)
	}
}

// fakeIMAP is a tiny scripted IMAP server that records every command.
type fakeIMAP struct {
	ln       net.Listener
	mu       sync.Mutex
	commands []string
	pass     string
	msgs     []string
	sent     []string
}

func startIMAP(t *testing.T, pass string, msgs []string) *fakeIMAP {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIMAP{ln: ln, pass: pass, msgs: msgs}
	go f.serve()
	t.Cleanup(func() { ln.Close() })
	return f
}

func (f *fakeIMAP) serve() {
	for {
		c, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handle(c)
	}
}

func (f *fakeIMAP) handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	fmt.Fprint(c, "* OK fake ready\r\n")
	open := f.msgs
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		f.mu.Lock()
		f.commands = append(f.commands, line)
		f.mu.Unlock()
		parts := strings.SplitN(line, " ", 3)
		tag, cmd := parts[0], strings.ToUpper(parts[1])
		rest := ""
		if len(parts) > 2 {
			rest = parts[2]
		}
		switch cmd {
		case "LOGIN":
			if !strings.HasSuffix(rest, quote(f.pass)) {
				fmt.Fprintf(c, "%s NO [AUTHENTICATIONFAILED] Invalid credentials\r\n", tag)
				continue
			}
			fmt.Fprintf(c, "%s OK logged in\r\n", tag)
		case "EXAMINE":
			open = f.msgs
			if rest != quote("INBOX") {
				open = f.sent
			}
			fmt.Fprintf(c, "* %d EXISTS\r\n%s OK [READ-ONLY] done\r\n", len(open), tag)
		case "LIST":
			fmt.Fprintf(c, "* LIST (\\HasNoChildren) \"/\" \"INBOX\"\r\n* LIST (\\HasNoChildren \\Sent) \"/\" \"[Gmail]/Gesendet\"\r\n%s OK\r\n", tag)
		case "UID":
			if strings.HasPrefix(rest, "SEARCH") {
				var ids []string
				for i := range open {
					ids = append(ids, fmt.Sprint(100+i))
				}
				fmt.Fprintf(c, "* SEARCH %s\r\n%s OK search done\r\n", strings.Join(ids, " "), tag)
				continue
			}
			for i, m := range open {
				hdr, body, _ := strings.Cut(m, "\r\n\r\n")
				hdr += "\r\n\r\n"
				fmt.Fprintf(c, "* %d FETCH (UID %d BODY[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID CONTENT-TYPE CONTENT-TRANSFER-ENCODING)] {%d}\r\n%s BODY[TEXT]<0> {%d}\r\n%s)\r\n",
					i+1, 100+i, len(hdr), hdr, len(body), body)
			}
			fmt.Fprintf(c, "%s OK fetch done\r\n", tag)
		case "LOGOUT":
			fmt.Fprintf(c, "* BYE\r\n%s OK bye\r\n", tag)
			return
		default:
			fmt.Fprintf(c, "%s BAD unexpected\r\n", tag)
		}
	}
}

func TestFetchReadOnly(t *testing.T) {
	msgs := []string{
		eml("Maya <maya@stripe.com>", "Interview invitation", "We would like to invite you to interview. {not a literal}\r\nShare your availability."),
		eml("Razorpay <careers@razorpay.com>", "Update", "Unfortunately we will not be moving forward."),
	}
	f := startIMAP(t, `p@ss"w`, msgs)
	port := f.ln.Addr().(*net.TCPAddr).Port
	cfg := Config{Host: "127.0.0.1", Port: port, User: "me@example.com", Password: `p@ss"w`, Plain: true}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	got, err := Fetch(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].UID == 0 {
		t.Fatalf("got %+v", got)
	}
	rs := Scan(got, companies)
	if len(rs) != 2 {
		t.Fatalf("scan: %+v", rs)
	}
	f.mu.Lock()
	commands := append([]string(nil), f.commands...)
	f.mu.Unlock()
	for _, c := range commands {
		up := strings.ToUpper(c)
		for _, bad := range []string{" SELECT", " STORE", " EXPUNGE", " DELETE", " MOVE", " COPY", " APPEND"} {
			if strings.Contains(up, bad) {
				t.Errorf("wrote to the mailbox: %q", c)
			}
		}
		if strings.Contains(up, "FETCH") && (!strings.Contains(up, "BODY.PEEK") || strings.Contains(up, "BODY[")) {
			t.Errorf("fetch without PEEK: %q", c)
		}
	}
	// with the sent folder, whatever it is called: headers only
	f.mu.Lock()
	f.sent, f.commands = []string{"From: me@example.com\r\nTo: Jo <jo@acme.dev>\r\nCc: sam@acme.dev\r\nSubject: Hi\r\nMessage-ID: <s1@me>\r\nDate: Tue, 01 Dec 2026 10:00:00 +0000\r\n\r\nprivate"}, nil
	f.mu.Unlock()
	in, sent, err := FetchWithSent(ctx, cfg)
	if err != nil || len(in) != 2 || len(sent) != 1 || strings.Join(sent[0].ToAddrs, " ") != "jo@acme.dev sam@acme.dev" || sent[0].MessageID != "s1@me" {
		t.Fatalf("%v %+v %+v", err, in, sent)
	}
	f.mu.Lock()
	commands = append([]string(nil), f.commands...)
	f.mu.Unlock()
	last := ""
	for _, c := range commands {
		if strings.Contains(c, "FETCH") {
			last = c
		}
		if strings.Contains(c, " SELECT") || strings.Contains(c, "BODY[") {
			t.Errorf("wrote to the mailbox: %q", c)
		}
	}
	if strings.Contains(last, "PEEK[TEXT]") {
		t.Errorf("the text of sent mail must not be read: %q", last)
	}
	if err := Try(ctx, cfg); err != nil {
		t.Errorf("the settings work: %v", err)
	}
	// wrong password
	cfg.Password = "nope"
	if _, err := Fetch(ctx, cfg); !errors.Is(err, ErrAuth) {
		t.Fatalf("want ErrAuth, got %v", err)
	}
}

func TestBouncesAndAutoReplies(t *testing.T) {
	bounce := "From: Mail Delivery Subsystem <mailer-daemon@googlemail.com>\r\nTo: me@example.com\r\nSubject: Delivery Status Notification (Failure)\r\n" +
		"In-Reply-To: <s1@me>\r\nReferences: <s0@me> <s1@me>\r\nContent-Type: text/plain\r\n\r\nAddress not found\r\nYour message wasn't delivered to jo@acme.dev because the address couldn't be found.\r\n"
	m, err := Parse([]byte(bounce))
	if err != nil || len(m.Failed) != 1 || m.Failed[0] != "jo@acme.dev" || strings.Join(m.Refs, " ") != "s1@me s0@me s1@me" {
		t.Errorf("%v %+v", err, m)
	}
	m, _ = Parse([]byte("From: postmaster@acme.dev\r\nSubject: Undeliverable: Hi\r\n\r\nFinal-Recipient: rfc822; sam@acme.dev\r\nAction: delayed\r\n"))
	if len(m.Failed) != 0 {
		t.Errorf("a delay is not a failure: %+v", m.Failed)
	}
	m, _ = Parse([]byte("From: jo@acme.dev\r\nSubject: Hi\r\n\r\nThis wasn't delivered to sam@acme.dev, says our joke bot.\r\n"))
	if len(m.Failed) != 0 || m.AutoReply {
		t.Error("only a mail system reports failures")
	}
	for _, h := range []string{"Subject: Automatic reply: Hi", "Subject: Hi\r\nAuto-Submitted: auto-replied (vacation)"} {
		if m, _ = Parse([]byte("From: jo@acme.dev\r\n" + h + "\r\n\r\nBack Monday.\r\n")); !m.AutoReply {
			t.Errorf("not seen as an auto-reply: %s", h)
		}
	}
}

func TestHostByMailRecord(t *testing.T) {
	for mx, want := range map[string]string{"aspmx.l.google.com.": "imap.gmail.com", "acme-dev.mail.protection.outlook.com.": "outlook.office365.com", "mx2.zoho.in.": "imap.zoho.in", "mx.notgoogle.com.": ""} {
		if got := hostByMX([]*net.MX{{Host: mx}}); got != want {
			t.Errorf("%s: %q, want %q", mx, got, want)
		}
	}
}

func TestConfigRules(t *testing.T) {
	c := Config{Host: "imap.example.com", User: "a@b.c", Password: "x", Plain: true}
	if err := c.defaults(time.Now()); err == nil {
		t.Fatal("plain IMAP to a remote host must be refused")
	}
	if HostFor("someone@gmail.com") != "imap.gmail.com" || HostFor("x@unknown.tld") != "" {
		t.Fatal("HostFor")
	}
	c = Config{User: "a@gmail.com", Password: "x"}
	if err := c.defaults(time.Now()); err != nil || c.Host != "imap.gmail.com" || c.Port != 993 || c.Folder != "INBOX" {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	if !strings.Contains(AppPasswordHelp("imap.gmail.com"), "apppasswords") {
		t.Fatal("gmail help")
	}
}

func TestAlerts(t *testing.T) {
	li := Message{FromDomain: "linkedin.com", Text: `Your job alert for software engineer intern

Software Engineer Intern
Northwind Labs
Bengaluru, Karnataka, India (Hybrid)
View job: https://www.linkedin.com/comm/jobs/view/4012345678/?trackingId=abc&refId=x

Backend Developer
Fabrikam · Remote
https://www.linkedin.com/comm/jobs/view/backend-developer-at-fabrikam-4099999999?trk=eml

See all jobs
https://www.linkedin.com/comm/jobs/search?keywords=x`}
	indeed := Message{FromDomain: "indeed.com", Text: "Junior Go Developer\nContoso\nPune, Maharashtra\nhttps://in.indeed.com/rc/clk?jk=0123456789abcdef&from=ja\n"}
	fake := Message{FromDomain: "linkedin.com.evil.example", Text: "Great Job\nScam Co\nhttps://www.linkedin.com/comm/jobs/view/4011111111"}
	html := htmlToText(`<table><tr><td><a href="https://www.linkedin.com/comm/jobs/view/4022222222/?x=1"><b>Data Analyst</b></a></td></tr><tr><td>Tailspin</td></tr></table>`)
	if !strings.Contains(html, "https://www.linkedin.com/comm/jobs/view/4022222222") {
		t.Fatalf("an HTML alert must keep its job links: %q", html)
	}

	got := Alerts([]Message{li, indeed, fake})
	want := []Alert{
		{"LinkedIn", "Software Engineer Intern", "Northwind Labs", "Bengaluru, Karnataka, India (Hybrid)", "https://www.linkedin.com/jobs/view/4012345678"},
		{"LinkedIn", "Backend Developer", "Fabrikam", "Remote", "https://www.linkedin.com/jobs/view/4099999999"},
		{"Indeed", "Junior Go Developer", "Contoso", "Pune, Maharashtra", "https://in.indeed.com/viewjob?jk=0123456789abcdef"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d alerts: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("alert %d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}
