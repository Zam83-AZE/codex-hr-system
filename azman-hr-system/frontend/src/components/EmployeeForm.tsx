import React, { useState } from 'react';

const EmployeeForm = ({ employee, onSubmit }) => {
    const [formData, setFormData] = useState({
        name: employee ? employee.name : '',
        passportInfo: employee ? employee.passportInfo : '',
        education: employee ? employee.education : '',
        workExperience: employee ? employee.workExperience : '',
        certifications: employee ? employee.certifications : '',
        familyMembers: employee ? employee.familyMembers : '',
        contactInfo: employee ? employee.contactInfo : '',
    });

    const handleChange = (e) => {
        const { name, value } = e.target;
        setFormData({
            ...formData,
            [name]: value,
        });
    };

    const handleSubmit = (e) => {
        e.preventDefault();
        onSubmit(formData);
    };

    return (
        <form onSubmit={handleSubmit} className="employee-form">
            <h2>{employee ? 'Edit Employee' : 'Add Employee'}</h2>
            <div>
                <label>Name:</label>
                <input type="text" name="name" value={formData.name} onChange={handleChange} required />
            </div>
            <div>
                <label>Passport Information:</label>
                <input type="text" name="passportInfo" value={formData.passportInfo} onChange={handleChange} />
            </div>
            <div>
                <label>Education:</label>
                <input type="text" name="education" value={formData.education} onChange={handleChange} />
            </div>
            <div>
                <label>Work Experience:</label>
                <input type="text" name="workExperience" value={formData.workExperience} onChange={handleChange} />
            </div>
            <div>
                <label>Certifications:</label>
                <input type="text" name="certifications" value={formData.certifications} onChange={handleChange} />
            </div>
            <div>
                <label>Family Members:</label>
                <input type="text" name="familyMembers" value={formData.familyMembers} onChange={handleChange} />
            </div>
            <div>
                <label>Contact Information:</label>
                <input type="text" name="contactInfo" value={formData.contactInfo} onChange={handleChange} />
            </div>
            <button type="submit">{employee ? 'Update' : 'Add'} Employee</button>
        </form>
    );
};

export default EmployeeForm;