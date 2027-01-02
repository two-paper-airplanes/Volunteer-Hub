package main //tells Go that file belongs to an executable program

import ( //imports standard library packages
	"encoding/json" //json package needed to verify email & pwd
	"fmt"           //used for printing text
	"net/http"      //provides web-server functionality
	"database/sql"
	_ "modernc.org/sqlite" // _ means we dont directly call a function from it but we need it for the set up sideeffects
	"golang.org/x/crypto/bcrypt" //prevents passwords from being stored as plaintext
)

type LoginRequest struct { //tells go to create a type called LoginRequest and store a string as the email & pwd and match the JSON keys to them.
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type LoginResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

type Organisation struct {
	ID             int `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	CauseArea      string `json:"cause_area"`
	Location       string `json:"location"`
	WebsiteURL     string `json:"website_url"`
	ApplicationURL string `json:"application_url"`
}

var database *sql.DB

var organisations = []Organisation{
	{
		ID:          1,
		Name:        "Food from the Heart",
		Description: "Supports low-income families through food distribution.",
		CauseArea:   "Community support",
		Location:    "Singapore",
		WebsiteURL:  "https://www.foodfromtheheart.sg/",
		ApplicationURL: "https://www.foodfromtheheart.sg/opportunities-to-help/",
	},
	{
		ID:          2,
		Name:        "ACRES",
		Description: "Protects wildlife and promotes animal welfare through rescue, education, and outreach.",
		CauseArea:   "Animal welfare",
		Location:    "Singapore",
		WebsiteURL:  "https://acres.org.sg/",
		ApplicationURL: "https://acres.org.sg/get-involved/",
	},
	{
		ID:          3,
		Name:        "Singapore Red Cross",
		Description: "Supports communities through humanitarian, health, and social care programmes.",
		CauseArea:   "Humanitarian support",
		Location:    "Singapore",
		WebsiteURL:  "https://www.redcross.sg/",
		ApplicationURL: "https://www.redcross.sg/get-involved/volunteering/",
	},
	{
		ID:          4,
		Name:        "AWARE Singapore",
		Description: "Works to improve gender equality and support women through advocacy and services.",
		CauseArea:   "Social justice",
		Location:    "Singapore",
		WebsiteURL:  "https://www.aware.org.sg/",
		ApplicationURL: "https://www.aware.org.sg/volunteer-centre/vol-descriptions/",
	},
	{
		ID:          5,
		Name:        "Filos Community Services",
		Description: "Supports families, children, youth, and seniors through community programmes.",
		CauseArea:   "Family and community support",
		Location:    "Singapore",
		WebsiteURL:  "https://www.filos.sg/",
		ApplicationURL: "https://www.filos.sg/faq",
	},
	{
		ID:          6,
		Name:        "Willing Hearts",
		Description: "Prepares and distributes meals to vulnerable individuals and families in Singapore.",
		CauseArea:   "Food support",
		Location:    "Singapore",
		WebsiteURL:  "https://willinghearts.org.sg/",
		ApplicationURL: "https://willinghearts.org.sg/volunteer/",
	},
	{
		ID:          7,
		Name:        "Guide Dogs Singapore",
		Description: "Supports persons with visual impairment and promotes guide dog inclusion.",
		CauseArea:   "Disability support",
		Location:    "Singapore",
		WebsiteURL:  "https://guidedogs.org.sg/",
		ApplicationURL: "https://guidedogs.org.sg/get-involved/",
	},
	{
		ID:          8,
		Name:        "RSVP Singapore",
		Description: "Engages senior volunteers in programmes that support active ageing and community wellbeing.",
		CauseArea:   "Elderly support",
		Location:    "Singapore",
		WebsiteURL:  "https://rsvp.org.sg/",
		ApplicationURL: "https://rsvp.org.sg/volunteer/",
	},
	{
		ID:          9,
		Name:        "Habitat for Humanity Singapore",
		Description: "Works with communities to improve housing conditions and support families in need.",
		CauseArea:   "Housing and community development",
		Location:    "Singapore",
		WebsiteURL:  "https://www.habitat.org.sg/",
		ApplicationURL: "https://www.habitat.org.sg/get-involved/volunteer/",
	},
	{
		ID:          10,
		Name:        "Lions Befrienders Service Association",
		Description: "Supports vulnerable seniors through befriending, care, and community programmes.",
		CauseArea:   "Elderly support",
		Location:    "Singapore",
		WebsiteURL:  "https://www.lionsbefrienders.org.sg/",
		ApplicationURL: "https://www.lionsbefrienders.org.sg/volunteer/",
	},
}

func organisationHandler(w http.ResponseWriter, r *http.Request) {
	
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")

	//allow only GET
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//tell client that we're return json
	w.Header().Set("Content-Type", "application/json")

	//encode the organisation slice
	json.NewEncoder(w).Encode(organisations)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		return
	}

	var loginRequest LoginRequest //login request only SUBMITS the email & password and saves as json. does not verify if its correct.

	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("Email:", loginRequest.Email)
	fmt.Println("Password:", loginRequest.Password)

	var storedPasswordHash string

	err = database.QueryRow(
		"SELECT password_hash FROM users WHERE email = ?",
		loginRequest.Email,
	).Scan(&storedPasswordHash)

	if err == sql.ErrNoRows {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		response := LoginResponse{
			Message: "Invalid email or password",
			Success: false,
		}

		json.NewEncoder(w).Encode(response)
		return
	}

	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(storedPasswordHash),
		[]byte(loginRequest.Password),
	)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		response := LoginResponse{
			Message: "Invalid email or password",
			Success: false,
		}

		json.NewEncoder(w).Encode(response)
		return
	}

	response := LoginResponse{ //writes the response as JSON instead of plaintext to be received by frontend
		Message: "Login successful!",
		Success: true,
	}

	w.Header().Set("Content-Type", "application/json") //tells browser that response is in JSON
	json.NewEncoder(w).Encode(response)                //converts the Go struct into JSON and sends to client
	return
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var registerRequest RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&registerRequest)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if registerRequest.Email == "" ||
		registerRequest.Password == "" ||
		registerRequest.DisplayName == "" {
		http.Error(w, "all fields are required", http.StatusBadRequest)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(registerRequest.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		http.Error(w, "failed to secure password", http.StatusInternalServerError)
		return
	}

	_, err = database.Exec(
		`INSERT INTO users (email, password_hash, display_name)
		 VALUES (?, ?, ?)`,
		registerRequest.Email,
		string(passwordHash),
		registerRequest.DisplayName,
	)
	if err != nil {
		http.Error(w, "could not create account", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)

	response := LoginResponse{
		Message: "Account created successfully",
		Success: true,
	}

	json.NewEncoder(w).Encode(response)
}

func openDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "volunteerhub.db") //opens/creates volunteerhub.db
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil { //checks that the connection works
		db.Close()
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		display_name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(createUsersTable)
	return err
}

func main() {
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/organisations", organisationHandler)
	http.HandleFunc("/api/register", registerHandler)

	var err error
	database, err = openDatabase()	
	if err != nil {
		fmt.Println("Failed to open database:", err)
		return
	}
	
	if err := createTables(database); err != nil {
		fmt.Println("Failed to create database tables:", err)
		return
	}
	fmt.Println("Database tables ready")

	defer database.Close()

	fmt.Println("Database connected")
	fmt.Println("Server running at http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}
