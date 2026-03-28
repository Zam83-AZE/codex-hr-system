package models

type Employee struct {
    ID                int      `json:"id"`
    FirstName         string   `json:"first_name"`
    LastName          string   `json:"last_name"`
    Email             string   `json:"email"`
    Phone             string   `json:"phone"`
    Address           string   `json:"address"`
    Position          string   `json:"position"`
    Department        string   `json:"department"`
    Education         []Education `json:"education"`
    WorkExperience    []WorkExperience `json:"work_experience"`
    Certifications    []Certification `json:"certifications"`
    FamilyMembers     []FamilyMember `json:"family_members"`
    Status            string   `json:"status"` // e.g., "candidate", "employee", "terminated"
}

type Education struct {
    Degree      string `json:"degree"`
    Institution string `json:"institution"`
    Year        int    `json:"year"`
}

type WorkExperience struct {
    CompanyName string `json:"company_name"`
    Position    string `json:"position"`
    StartDate   string `json:"start_date"`
    EndDate     string `json:"end_date"`
}

type Certification struct {
    Name        string `json:"name"`
    IssuedBy    string `json:"issued_by"`
    IssueDate   string `json:"issue_date"`
}

type FamilyMember struct {
    Name  string `json:"name"`
    Relation string `json:"relation"`
    Age   int    `json:"age"`
}