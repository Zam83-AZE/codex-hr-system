import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getCandidateDetails } from '../services/api';
import './CandidateDetail.css';

const CandidateDetail = () => {
    const { candidateId } = useParams();
    const [candidate, setCandidate] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        const fetchCandidateDetails = async () => {
            try {
                const data = await getCandidateDetails(candidateId);
                setCandidate(data);
            } catch (err) {
                setError('Failed to fetch candidate details');
            } finally {
                setLoading(false);
            }
        };

        fetchCandidateDetails();
    }, [candidateId]);

    if (loading) {
        return <div>Loading...</div>;
    }

    if (error) {
        return <div>{error}</div>;
    }

    return (
        <div className="candidate-detail">
            <h1>Candidate Details</h1>
            {candidate ? (
                <div>
                    <h2>{candidate.name}</h2>
                    <p><strong>Passport Information:</strong> {candidate.passportInfo}</p>
                    <p><strong>Education:</strong> {candidate.education}</p>
                    <p><strong>Experience:</strong> {candidate.experience}</p>
                    <p><strong>Certificates:</strong> {candidate.certificates.join(', ')}</p>
                    <p><strong>Family Members:</strong> {candidate.familyMembers.join(', ')}</p>
                    <p><strong>Contact Information:</strong> {candidate.contactInfo}</p>
                </div>
            ) : (
                <p>No candidate found.</p>
            )}
        </div>
    );
};

export default CandidateDetail;