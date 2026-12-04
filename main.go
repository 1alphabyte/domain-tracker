package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// Handle the /api/login route
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Decode the JSON request body (should have the username and password)
	var loginReq LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Make sure the username and password are not empty
	if loginReq.Username == "" || loginReq.Password == "" {
		http.Error(w, "Missing credentials", http.StatusUnauthorized)
		return
	}

	// Find the user with the username in the DB
	var user DbUser
	err := db.QueryRow(context.TODO(), "SELECT id, password FROM users WHERE username = $1", loginReq.Username).Scan(&user.ID, &user.Password)
	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Invalid username or password", http.StatusForbidden)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	// Compare the provided password with the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginReq.Password)); err != nil {
		http.Error(w, "Invalid username or password", http.StatusForbidden)
		return
	}

	// generate a new session token
	token := generateSessionToken()
	// store token in the database
	_, err = db.Exec(context.TODO(), "INSERT INTO sessions (token, userId, expires) VALUES ($1, $2, $3)", token, user.ID, time.Now().Add(48*time.Hour))
	if err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	// Set cookie on client
	w.Header().Set("Set-Cookie", "session="+token+"; Max-Age=86400; Path=/; httpOnly; SameSite=Strict; Secure")
}

// Handle the /api/get route
func getHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Get all rows from the domains SQL table
	rows, err := db.Query(context.TODO(), "SELECT * FROM domains")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	defer rows.Close()

	// Convert all rows to a array of JSON objects
	domains, err := pgx.CollectRows(rows, pgx.RowToStructByName[Domain])
	if err != nil {
		http.Error(w, "Error reading domains", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	// Check if there are no domains
	if len(domains) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Return the domains as JSON to the client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(domains)
}

// Handle the /api/edit route
func editHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Decode the JSON request body
	var req EditReqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}

	// Make sure the required fields are present
	if req.ID == 0 || req.ClientID == 0 {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	c, err := db.Exec(context.TODO(), "UPDATE domains SET clientid = $1, notes = $2 WHERE id = $3", req.ClientID, req.Notes, req.ID)
	if err != nil {
		http.Error(w, "Failed to update domain", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	// Make sure the domain was found (and updated)
	if c.RowsAffected() == 0 {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}
}

// Handle (/api/add) adding a domain to the DB and fetching additional (required) metadata (using RDAP [preferred] or whois)
func addHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Decode the JSON request body
	var domain DomainReqBody
	if err := json.NewDecoder(r.Body).Decode(&domain); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}
	// Make sure the required fields are present
	if domain.ClientID == 0 || domain.Domain == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Fetch domain data (helpers.go)
	exp, ns, reg, rawData, dns, err := fetchDomainData(domain.Domain)
	if err != nil {
		http.Error(w, "Failed to fetch domain data", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	// Insert the new domain into the DB
	_, err = db.Exec(context.TODO(), "INSERT INTO domains (domain, expiration, nameservers, registrar, dns, clientid, rawwhoisdata, notes) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
		domain.Domain,
		exp,
		ns,
		reg,
		dns,
		domain.ClientID,
		rawData,
		domain.Notes,
	)
	if err != nil {
		log.Print(err)
		http.Error(w, "Failed to add domain", http.StatusInternalServerError)
		return
	}
}

func clientHandler(w http.ResponseWriter, r *http.Request) {
	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	switch r.Method {
	case "GET":
		clientListHandler(w)
	case "POST":
		clientAddHandler(w, r)
	case "PUT":
		clientImportHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func clientHandlerWithID(w http.ResponseWriter, r *http.Request) {
	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	// Extract the ID from the URL path
	// Expected format: DELETE /api/client/:id
	id := strings.Split(r.URL.Path, "/")[3]
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "PATCH":
		clientEditHandler(w, r, id)
	case "DELETE":
		deleteClientHandler(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func clientListHandler(w http.ResponseWriter) {
	// Get all rows from the clients SQL table
	rows, err := db.Query(context.TODO(), "SELECT * FROM clients")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	defer rows.Close()

	// Convert all rows to a array of JSON objects
	clients, err := pgx.CollectRows(rows, pgx.RowToStructByName[Client])
	if err != nil {
		http.Error(w, "Error reading clients", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	// Check if there are no clients
	if len(clients) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clients)
}

func clientImportHandler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			log.Println("panic occurred:", err)
			http.Error(w, "Bad Request", 400)
			return
		}
	}()

	var reqBody map[string]any

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}

	var res string
	send := func(msg string) {
		log.Println(msg)
		res += msg + "\n"
	}

	for client, b := range reqBody {
		purh := b.(map[string]any)["purh"].([]any)
		tech := b.(map[string]any)["tech"].([]any)

		purhStrings := make([]string, len(purh))
		for i, value := range purh {
			purhStrings[i] = value.(string)
		}
		techStrings := make([]string, len(tech))
		for i, value := range tech {
			techStrings[i] = value.(string)
		}
		if client == "" || (len(purhStrings) <= 0 && len(techStrings) <= 0) {
			send("Skipping client due to missing required fields: " + client)
			continue
		}

		var cID int
		var name string
		err := db.QueryRow(context.TODO(), "SELECT id, name FROM clients WHERE name ILIKE '%' || $1 || '%'", client).Scan(&cID, &name)
		if err == pgx.ErrNoRows {
			_, err := db.Exec(context.TODO(), "INSERT INTO clients (name, techEmail, purchaseEmail) VALUES ($1, $2, $3)", client, strings.Join(techStrings, ","), strings.Join(purhStrings, ","))
			if err != nil {
				send("Failed to insert client: " + err.Error())
				continue
			}
			send("Inserted: " + client)
		} else if err != nil {
			send("Failed to check if client exists: " + err.Error())
			http.Error(w, err.Error(), 500)
			return
		}
		send("Adding emails to " + client)
		_, err = db.Exec(context.TODO(), "UPDATE clients SET techEmail = $1, purchaseEmail = $2 WHERE id = $3", strings.Join(techStrings, ","), strings.Join(purhStrings, ","), cID)
		if err != nil {
			http.Error(w, "Failed to update client", http.StatusInternalServerError)
			log.Print(err)
			return
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(res))
}

func clientEditHandler(w http.ResponseWriter, r *http.Request, id string) {
	var req Client

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}
	if req.Name == "" || (req.TechEmail == "" && req.PurchaseEmail == "") {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	c, err := db.Exec(context.TODO(), "UPDATE clients SET name = $1, techEmail = $2, purchaseEmail = $3 WHERE id = $4", req.Name, req.TechEmail, req.PurchaseEmail, id)
	if err != nil {
		http.Error(w, "Failed to update client", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	// Make sure the client was found (and updated)
	if c.RowsAffected() == 0 {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
}

func clientAddHandler(w http.ResponseWriter, r *http.Request) {
	// Get the request body and parse it
	var client Client
	if err := json.NewDecoder(r.Body).Decode(&client); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}

	// Make sure the required fields are present
	if client.Name == "" || (client.TechEmail == "" && client.PurchaseEmail == "") {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	_, err := db.Exec(context.TODO(), "INSERT INTO clients (name, techEmail, purchaseEmail) VALUES ($1, $2, $3)", client.Name, client.TechEmail, client.PurchaseEmail)
	if err != nil {
		http.Error(w, "Failed to add client", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(client)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract the ID from the URL path
	// Expected format: /api/delete/:id
	id := strings.Split(r.URL.Path, "/")[3]
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	c, err := db.Exec(context.TODO(), "DELETE FROM domains WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Failed to delete domain", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	// Make sure the domain was found (and deleted)
	if c.RowsAffected() == 0 {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}
}

func deleteClientHandler(w http.ResponseWriter, r *http.Request, id string) {
	c, err := db.Exec(context.TODO(), "DELETE FROM clients WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Failed to delete client", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	// Make sure the client was found (and deleted)
	if c.RowsAffected() == 0 {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
}

// Allow all domains to be refreshed manually via SSE — streams live progress to the client
func manRefHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	progress := make(chan string, 100)

	go func() {
		updateDomains(progress)
		sendExpDomReminders(progress)
		sendEmailToClient(getExpiringByClient(), progress)
		conf := getConfig()
		conf.LastReminderSent = time.Now()
		writeConfig(conf)
		close(progress)
	}()

	ctx := r.Context()
	for {
		select {
		case msg, ok := <-progress:
			if !ok {
				fmt.Fprintf(w, "event: done\ndata: \n\n")
				flusher.Flush()
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}

// Allow adding domain to track TLS certs
func tlsAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Decode the JSON request body
	var domain DomainReqBody
	if err := json.NewDecoder(r.Body).Decode(&domain); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println(err)
		return
	}
	// Make sure the required fields are present
	if domain.ClientID == 0 || domain.Domain == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	commonName, validTo, issuer, rawData, err := getTLSCert(domain.Domain)
	if err != nil {
		http.Error(w, "Failed to fetch TLS certificate", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	// Insert the new domain into the DB
	_, err = db.Exec(context.TODO(), "INSERT INTO crts (domain, commonName, expiration, authority, clientId, rawData, notes) VALUES ($1, $2, $3, $4, $5, $6, $7);",
		domain.Domain,
		commonName,
		validTo,
		issuer,
		domain.ClientID,
		rawData,
		domain.Notes,
	)
	if err != nil {
		log.Print(err)
		http.Error(w, "Failed to add domain", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func tlsListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Get all rows from the crts SQL table
	rows, err := db.Query(context.TODO(), "SELECT * FROM crts")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	defer rows.Close()

	// Convert all rows to a array of JSON objects
	domains, err := pgx.CollectRows(rows, pgx.RowToStructByName[TLSDomain])
	if err != nil {
		http.Error(w, "Error reading domains", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	// Check if there are no domains
	if len(domains) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Return the domains as JSON to the client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(domains)
}

func deleteTLSHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check session token
	userID, err := checkSessionToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	} else if userID != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract the ID from the URL path
	// Expected format: /api/delete/:id
	id := strings.Split(r.URL.Path, "/")[3]
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	c, err := db.Exec(context.TODO(), "DELETE FROM crts WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Failed to delete domain", http.StatusInternalServerError)
		log.Print(err)
		return
	}
	// Make sure the domain was found (and deleted)
	if c.RowsAffected() == 0 {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}
}

func main() {
	// Initialize the database connection pool
	db = setupDatabase()
	defer db.Close()

	// Initialize the database (create tables if they don't exist)
	InitDBSetup()

	// Backgrounds tasks using a goroutine and ticker
	// Send weekly expiration reminders and update domain info
	// Runs every 7 days
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		for range ticker.C {
			// Check nameservers every 24 hours
			detectNameserverChanges()

			conf := getConfig()
			interval, err := time.ParseDuration(conf.RefreshInterval)
			if err != nil {
				log.Fatalf("Invalid refresh interval in config: %v\nUse standard Go time format", err)
				return
			}
			// Check if a week has passed since last run
			if time.Since(conf.LastReminderSent) >= interval {
				log.Println("Running weekly background tasks...")
				dbCleanup()
				updateDomains(nil)
				sendExpDomReminders(nil)
				sendEmailToClient(getExpiringByClient(), nil)
				updateTLSCerts()
				sendTLSExpirationReminders()
				// Write last run
				conf.LastReminderSent = time.Now()
				writeConfig(conf)
			}
		}
	}()

	// Set up HTTP routes
	mux := http.NewServeMux()

	mux.HandleFunc("/api/login", loginHandler)
	mux.HandleFunc("/api/get", getHandler)
	mux.HandleFunc("/api/edit", editHandler)
	mux.HandleFunc("/api/add", addHandler)
	mux.HandleFunc("/api/delete/", deleteHandler)
	mux.HandleFunc("/api/refreshAll", manRefHandler)
	mux.HandleFunc("/api/tlsAddDomain", tlsAddHandler)
	mux.HandleFunc("/api/tlsList", tlsListHandler)
	mux.HandleFunc("/api/tlsDelete/", deleteTLSHandler)
	mux.HandleFunc("/api/client", clientHandler)
	mux.HandleFunc("/api/client/", clientHandlerWithID)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		} else if r.URL.Path == "/" {
			http.Redirect(w, r, "/login/", http.StatusFound)
			return
		}

		absStaticDir, err := filepath.Abs("./static")
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Clean and join the path
		joinedPath := filepath.Join(absStaticDir, filepath.Clean(r.URL.Path))

		absJoinedPath, err := filepath.Abs(joinedPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		// Ensure the requested file is within the static directory
		if !strings.HasPrefix(absJoinedPath, absStaticDir+string(os.PathSeparator)) && absJoinedPath != absStaticDir {
			http.Error(w, "Permission denied", http.StatusForbidden)
			return
		}

		if _, err := os.Stat(absJoinedPath); os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, absJoinedPath)
	})

	if err := http.ListenAndServe(getConfig().ListenAddr, mux); err != nil {
		log.Fatal(err)
	}
}
