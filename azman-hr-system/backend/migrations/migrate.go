package migrations

import (
    "database/sql"
    "log"

    _ "github.com/go-sql-driver/mysql"
)

func Migrate(db *sql.DB) error {
    migrations := []string{
        "CREATE TABLE IF NOT EXISTS companies (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(255) NOT NULL, parent_id INT, location VARCHAR(255), voen VARCHAR(20), FOREIGN KEY (parent_id) REFERENCES companies(id))",
        "CREATE TABLE IF NOT EXISTS employees (id INT AUTO_INCREMENT PRIMARY KEY, company_id INT, name VARCHAR(255) NOT NULL, passport_info TEXT, education_info TEXT, experience_info TEXT, certificates TEXT, family_members TEXT, contact_info TEXT, status ENUM('candidate', 'employee', 'terminated') DEFAULT 'candidate', FOREIGN KEY (company_id) REFERENCES companies(id))",
        "CREATE TABLE IF NOT EXISTS users (id INT AUTO_INCREMENT PRIMARY KEY, username VARCHAR(255) NOT NULL UNIQUE, password VARCHAR(255) NOT NULL, role ENUM('holding_hr', 'company_hr') NOT NULL)",
    }

    for _, migration := range migrations {
        _, err := db.Exec(migration)
        if err != nil {
            log.Printf("Error executing migration: %s\n", err)
            return err
        }
    }

    return nil
}