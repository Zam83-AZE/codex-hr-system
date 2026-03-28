package service

import (
    "context"
    "errors"
    "sync"

    "github.com/yourusername/azman-hr-system/backend/internal/models"
)

type HRService struct {
    mu        sync.Mutex
    candidates map[int]*models.Candidate
    employees  map[int]*models.Employee
}

func NewHRService() *HRService {
    return &HRService{
        candidates: make(map[int]*models.Candidate),
        employees:  make(map[int]*models.Employee),
    }
}

func (s *HRService) AddCandidate(ctx context.Context, candidate *models.Candidate) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.candidates[candidate.ID]; exists {
        return errors.New("candidate already exists")
    }
    s.candidates[candidate.ID] = candidate
    return nil
}

func (s *HRService) UpdateCandidate(ctx context.Context, candidate *models.Candidate) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.candidates[candidate.ID]; !exists {
        return errors.New("candidate not found")
    }
    s.candidates[candidate.ID] = candidate
    return nil
}

func (s *HRService) DeleteCandidate(ctx context.Context, id int) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.candidates[id]; !exists {
        return errors.New("candidate not found")
    }
    delete(s.candidates, id)
    return nil
}

func (s *HRService) AddEmployee(ctx context.Context, employee *models.Employee) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.employees[employee.ID]; exists {
        return errors.New("employee already exists")
    }
    s.employees[employee.ID] = employee
    return nil
}

func (s *HRService) UpdateEmployee(ctx context.Context, employee *models.Employee) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.employees[employee.ID]; !exists {
        return errors.New("employee not found")
    }
    s.employees[employee.ID] = employee
    return nil
}

func (s *HRService) DeleteEmployee(ctx context.Context, id int) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.employees[id]; !exists {
        return errors.New("employee not found")
    }
    delete(s.employees, id)
    return nil
}

func (s *HRService) GetCandidate(ctx context.Context, id int) (*models.Candidate, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    candidate, exists := s.candidates[id]
    if !exists {
        return nil, errors.New("candidate not found")
    }
    return candidate, nil
}

func (s *HRService) GetEmployee(ctx context.Context, id int) (*models.Employee, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    employee, exists := s.employees[id]
    if !exists {
        return nil, errors.New("employee not found")
    }
    return employee, nil
}