import React, { useEffect, useState } from 'react';
import TreeView from '../components/TreeView';
import { fetchCompanyData } from '../services/api';

const CompanyTree = () => {
    const [companyData, setCompanyData] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        const getCompanyData = async () => {
            try {
                const data = await fetchCompanyData();
                setCompanyData(data);
            } catch (err) {
                setError(err.message);
            } finally {
                setLoading(false);
            }
        };

        getCompanyData();
    }, []);

    if (loading) {
        return <div>Loading...</div>;
    }

    if (error) {
        return <div>Error: {error}</div>;
    }

    return (
        <div>
            <h1>Company Structure</h1>
            {companyData ? <TreeView data={companyData} /> : <div>No data available</div>}
        </div>
    );
};

export default CompanyTree;