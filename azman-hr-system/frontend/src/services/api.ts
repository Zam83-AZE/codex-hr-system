import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8080';

const apiClient = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
});

// Authentication
export const login = async (credentials) => {
    const response = await apiClient.post('/auth/login', credentials);
    return response.data;
};

// Candidates
export const getCandidates = async () => {
    const response = await apiClient.get('/candidates');
    return response.data;
};

export const getCandidateById = async (id) => {
    const response = await apiClient.get(`/candidates/${id}`);
    return response.data;
};

export const createCandidate = async (candidateData) => {
    const response = await apiClient.post('/candidates', candidateData);
    return response.data;
};

export const updateCandidate = async (id, candidateData) => {
    const response = await apiClient.put(`/candidates/${id}`, candidateData);
    return response.data;
};

export const deleteCandidate = async (id) => {
    const response = await apiClient.delete(`/candidates/${id}`);
    return response.data;
};

// Employees
export const getEmployees = async () => {
    const response = await apiClient.get('/employees');
    return response.data;
};

export const getEmployeeById = async (id) => {
    const response = await apiClient.get(`/employees/${id}`);
    return response.data;
};

export const createEmployee = async (employeeData) => {
    const response = await apiClient.post('/employees', employeeData);
    return response.data;
};

export const updateEmployee = async (id, employeeData) => {
    const response = await apiClient.put(`/employees/${id}`, employeeData);
    return response.data;
};

export const deleteEmployee = async (id) => {
    const response = await apiClient.delete(`/employees/${id}`);
    return response.data;
};

// Company Structure
export const getCompanyStructure = async () => {
    const response = await apiClient.get('/company-structure');
    return response.data;
};