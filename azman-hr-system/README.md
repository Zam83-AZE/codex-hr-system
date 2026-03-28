# Azman HR System

## Overview
The Azman HR System is a comprehensive human resources management application designed for Azman Holding and its subsidiaries. The system allows HR personnel to manage candidates and employees efficiently, from the lowest subsidiary level up to the holding level. It features a minimalist design and provides essential functionalities for HR operations.

## Features
- **Hierarchical Structure**: Supports a parent-child relationship between the holding and its subsidiaries, allowing for organized management of HR data.
- **Candidate Management**: Enables the creation, editing, and deletion of candidate profiles, including detailed information such as passport details, education, work experience, certifications, family members, and contact information.
- **Employee Management**: Facilitates the conversion of candidates to employees and the termination of employment.
- **Role-Based Access Control**: HR personnel can log in to view and manage data based on their role:
  - Holding HR can view all subsidiaries' data.
  - Subsidiary HR can only view data related to their own subsidiary and its direct reports.
- **Dashboard**: Provides a summary dashboard displaying the number of candidates and terminations for each subsidiary.
- **Minimalist Design**: The frontend is designed with light blue colors for a clean and user-friendly interface.

## Technology Stack
- **Backend**: Go (Golang)
- **Frontend**: React with TypeScript
- **Database**: MariaDB
- **Containerization**: Docker and Docker Compose

## Project Structure
```
azman-hr-system
├── backend
│   ├── cmd
│   │   └── server
│   │       └── main.go
│   ├── internal
│   │   ├── api
│   │   │   └── handlers.go
│   │   ├── auth
│   │   │   └── auth.go
│   │   ├── db
│   │   │   └── mysql.go
│   │   ├── models
│   │   │   └── employee.go
│   │   └── service
│   │       └── hr_service.go
│   ├── configs
│   │   └── config.yaml
│   ├── migrations
│   │   └── migrate.go
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend
│   ├── package.json
│   ├── tsconfig.json
│   ├── public
│   │   └── index.html
│   └── src
│       ├── main.tsx
│       ├── App.tsx
│       ├── pages
│       │   ├── Dashboard.tsx
│       │   ├── CompanyTree.tsx
│       │   └── CandidateDetail.tsx
│       ├── components
│       │   ├── LoginForm.tsx
│       │   ├── EmployeeForm.tsx
│       │   └── TreeView.tsx
│       ├── services
│       │   └── api.ts
│       └── styles
│           └── theme.css
├── migrations
│   ├── 0001_init.sql
│   └── 0002_hr_schema.sql
├── docker-compose.yml
├── Dockerfile.frontend
├── .env.example
├── Makefile
└── README.md
```

## Setup Instructions
1. **Clone the Repository**: 
   ```
   git clone <repository-url>
   cd azman-hr-system
   ```

2. **Backend Setup**:
   - Navigate to the `backend` directory.
   - Build the Docker image:
     ```
     docker build -t azman-hr-backend .
     ```
   - Run the backend service using Docker Compose:
     ```
     docker-compose up
     ```

3. **Frontend Setup**:
   - Navigate to the `frontend` directory.
   - Install dependencies:
     ```
     npm install
     ```
   - Start the frontend application:
     ```
     npm start
     ```

## Usage
- Access the application through the designated URL after starting the services.
- Log in using the credentials provided for HR personnel.
- Navigate through the dashboard to manage candidates and employees.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.