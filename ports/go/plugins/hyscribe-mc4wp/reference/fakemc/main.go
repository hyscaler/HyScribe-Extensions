// SPDX-License-Identifier: AGPL-3.0-or-later

// Command fakemc answers as Mailchimp's API 3.0 does for the requests MC4WP
// sends, from fixed lists, members and campaigns, so that neither PHP nor
// the port ever reaches the real service. It serves HTTPS on :443 with a
// certificate for api.mailchimp.com and *.api.mailchimp.com from its own
// authority, whose certificate it writes to <dir>/ca.pem, and logs each
// request as a JSON line on stdout: never the key, only whether it matched.
//
//	fakemc -dir <folder> -key <the test key>
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"flag"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var key = flag.String("key", "", "the API key requests must carry")

func main() {
	dir := flag.String("dir", ".", "where ca.pem is written")
	addr := flag.String("addr", ":443", "address to listen on")
	flag.Parse()
	if *key == "" {
		log.Fatal("no -key")
	}
	cert, err := certificate(*dir)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: *addr, Handler: http.HandlerFunc(serve),
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	log.Fatal(srv.ListenAndServeTLS("", ""))
}

func certificate(dir string) (tls.Certificate, error) {
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fakemc test authority"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "api.mailchimp.com"},
		DNSNames: []string{"api.mailchimp.com", "*.api.mailchimp.com"}, NotBefore: now.Add(-time.Hour),
		NotAfter: now.Add(48 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	if err := os.WriteFile(filepath.Join(dir, "ca.pem"), caPEM, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafKey}, nil
}

type obj = map[string]any

// The fixed data. Members are found by email; a write answers the member
// as written and changes nothing, so every run answers the same.
var (
	members = map[string]obj{}
	lists   = []obj{
		{"id": "list1", "name": "Newsletter", "web_id": 101, "stats": obj{"member_count": 1234}, "marketing_permissions": false},
		{"id": "list2", "name": "Customers & Friends", "web_id": 102, "stats": obj{"member_count": 56}, "marketing_permissions": false},
	}
	mergeFields = map[string][]obj{
		"list1": {
			field("FNAME", "First Name", "text", nil), field("LNAME", "Last Name", "text", nil),
			field("PHONE", "Phone", "phone", obj{"phone_format": "none"}), field("WEBSITE", "Website", "url", nil),
			field("AGE", "Age", "number", nil), field("DATE", "Date", "date", obj{"date_format": "MM/DD/YYYY"}),
			field("BIRTHDAY", "Birthday", "birthday", obj{"date_format": "MM/DD"}), field("ADDRESS", "Address", "address", obj{"default_country": 164}),
			field("CHOICE", "Choice", "dropdown", obj{"choices": []string{"A", "B"}}), field("MESSAGE", "Message", "text", nil),
		},
		"list2": {field("FNAME", "First Name", "text", nil)},
	}
	categories = map[string][]obj{
		"list1": {{"id": "cat1", "title": "Colours", "type": "checkboxes"}, {"id": "cat2", "title": "Sizes", "type": "radio"}},
	}
	interests = map[string][]obj{
		"cat1": {{"id": "i1", "name": "Red"}, {"id": "i2", "name": "Blue"}},
		"cat2": {{"id": "i3", "name": "Small"}},
	}
	campaigns = []obj{
		{"id": "c1", "settings": obj{"title": "December issue", "subject_line": "News for December"},
			"send_time": "2026-12-01T09:30:00+00:00", "long_archive_url": "https://us1.campaign-archive.com/?u=1&id=c1"},
		{"id": "c2", "settings": obj{"title": "November issue", "subject_line": "News <for> November"},
			"send_time": "2026-11-01T09:30:00+00:00", "long_archive_url": "https://us1.campaign-archive.com/?u=1&id=c2"},
	}
)

func field(tag, name, kind string, options obj) obj {
	if options == nil {
		options = obj{}
	}
	return obj{"tag": tag, "name": name, "type": kind, "required": false, "default_value": "", "options": options, "public": true}
}

func init() {
	for _, m := range []obj{
		{"email_address": "subscribed@example.com", "status": "subscribed", "interests": obj{"i1": true, "i2": false, "i3": false},
			"merge_fields": obj{"FNAME": "Sub", "LNAME": "", "PHONE": "", "WEBSITE": "", "AGE": "", "DATE": "", "BIRTHDAY": "",
				"ADDRESS": "", "CHOICE": "", "MESSAGE": ""}},
		{"email_address": "pending@example.com", "status": "pending", "interests": obj{"i1": false, "i2": false, "i3": false},
			"merge_fields": obj{"FNAME": "", "LNAME": ""}},
	} {
		for _, l := range []string{"list1", "list2"} {
			c := obj{}
			for k, v := range m {
				c[k] = v
			}
			c["id"] = hash(m["email_address"].(string))
			c["list_id"] = l
			members[l+"/"+hash(m["email_address"].(string))] = c
		}
	}
}

func hash(email string) string {
	sum := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}

func problem(w http.ResponseWriter, status int, title, detail string) {
	answer(w, status, obj{"type": "https://mailchimp.com/developer/marketing/docs/errors/", "title": title,
		"status": status, "detail": detail, "instance": "fake-" + strconv.Itoa(status)})
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

func serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Fake-Mailchimp", "1")
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	auth := "bad"
	if got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Basic "); ok {
		if raw, err := base64.StdEncoding.DecodeString(got); err == nil && strings.HasSuffix(string(raw), ":"+*key) {
			auth = "ok"
		}
	}
	line, _ := json.Marshal(obj{"host": r.Host, "method": r.Method, "uri": r.URL.RequestURI(), "auth": auth,
		"user_agent": r.UserAgent(), "content_type": r.Header.Get("Content-Type"), "body": string(body)})
	os.Stdout.Write(append(line, '\n'))
	if auth != "ok" {
		problem(w, 401, "API Key Invalid", "Your API key may be invalid, or you've attempted to access the wrong datacenter.")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/3.0")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	var data obj
	if len(body) > 0 {
		_ = json.Unmarshal(body, &data)
	}
	switch {
	case path == "/" || path == "":
		answer(w, 200, obj{"account_id": "fakeaccount"})
	case parts[0] == "campaigns":
		count, _ := strconv.Atoi(r.URL.Query().Get("count"))
		if count <= 0 || count > len(campaigns) {
			count = len(campaigns)
		}
		answer(w, 200, obj{"campaigns": campaigns[:count]})
	case parts[0] == "lists" && len(parts) == 1:
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		page := []obj{}
		if offset < len(lists) {
			page = lists[offset:]
		}
		answer(w, 200, obj{"lists": page, "total_items": len(lists)})
	case parts[0] == "lists" && parts[1] == "listerr":
		problem(w, 500, "Internal Server Error", "An unexpected internal error has occurred.")
	case parts[0] == "lists" && len(parts) == 3 && parts[2] == "merge-fields":
		answer(w, 200, obj{"merge_fields": orEmpty(mergeFields[parts[1]])})
	case parts[0] == "lists" && len(parts) == 3 && parts[2] == "interest-categories":
		answer(w, 200, obj{"categories": orEmpty(categories[parts[1]])})
	case parts[0] == "lists" && len(parts) == 5 && parts[4] == "interests":
		answer(w, 200, obj{"interests": orEmpty(interests[parts[3]])})
	case parts[0] == "lists" && len(parts) == 3 && parts[2] == "members" && r.Method == "GET":
		members := []obj{}
		if parts[1] == "list1" {
			members = append(members, obj{"marketing_permissions": []obj{
				{"marketing_permission_id": "mp1", "text": "Email", "enabled": false},
				{"marketing_permission_id": "mp2", "text": "Direct Mail", "enabled": false}}})
		}
		answer(w, 200, obj{"members": members})
	case parts[0] == "lists" && len(parts) == 3 && parts[2] == "members" && r.Method == "POST":
		email, _ := data["email_address"].(string)
		if fail(w, email) {
			return
		}
		answer(w, 200, member(parts[1], email, data))
	case parts[0] == "lists" && len(parts) == 4 && parts[2] == "members":
		id := parts[1] + "/" + parts[3]
		m, found := members[id]
		if r.Method == "GET" {
			if !found {
				problem(w, 404, "Resource Not Found", "The requested resource could not be found.")
				return
			}
			answer(w, 200, m)
			return
		}
		email, _ := data["email_address"].(string)
		if email == "" && found {
			email, _ = m["email_address"].(string)
		}
		if fail(w, email) {
			return
		}
		written := member(parts[1], email, m)
		for k, v := range data {
			written[k] = v
		}
		answer(w, 200, written)
	case parts[0] == "lists" && len(parts) == 5 && parts[4] == "tags":
		if parts[3] == hash("tagfail@example.com") {
			problem(w, 400, "Invalid Resource", "The tag could not be added.")
			return
		}
		w.WriteHeader(204)
	default:
		problem(w, 404, "Resource Not Found", "The requested resource could not be found.")
	}
}

func orEmpty(list []obj) []obj {
	if list == nil {
		return []obj{}
	}
	return list
}

// fail answers the fixed failures of the addresses below.
func fail(w http.ResponseWriter, email string) bool {
	switch email {
	case "invalid@example.com":
		problem(w, 400, "Invalid Resource", email+" looks fake or invalid, please enter a real email address.")
	case "error@example.com":
		problem(w, 500, "Internal Server Error", "An unexpected internal error has occurred.")
	case "fields@example.com":
		answer(w, 400, obj{"type": "https://mailchimp.com/developer/marketing/docs/errors/", "title": "Invalid Resource", "status": 400,
			"detail": "Your merge fields were invalid. For field-specific details, see the 'errors' array.", "instance": "fake-fields",
			"errors": []obj{{"field": "FNAME", "message": "Too long"}, {"field": "", "message": "Something else"}}})
	case "s403@example.com", "s405@example.com", "s429@example.com", "s502@example.com", "s504@example.com", "s418@example.com":
		status, _ := strconv.Atoi(email[1:4])
		problem(w, status, "Status "+email[1:4], "A fixed failure.")
	case "akamai@example.com":
		answer(w, 503, obj{"type": "akamai_error_message", "title": "Service Unavailable", "ref_no": "Reference #fake.1"})
	default:
		return false
	}
	return true
}

func member(list, email string, data obj) obj {
	m := obj{"id": hash(email), "email_address": email, "list_id": list, "status": "subscribed", "merge_fields": obj{}, "interests": obj{}}
	for k, v := range data {
		m[k] = v
	}
	return m
}
