import React from 'react';

interface CompanyNode {
    id: string;
    name: string;
    children?: CompanyNode[];
}

interface TreeViewProps {
    data: CompanyNode[];
}

const TreeNode: React.FC<{ node: CompanyNode }> = ({ node }) => {
    return (
        <li>
            {node.name}
            {node.children && node.children.length > 0 && (
                <ul>
                    {node.children.map(child => (
                        <TreeNode key={child.id} node={child} />
                    ))}
                </ul>
            )}
        </li>
    );
};

const TreeView: React.FC<TreeViewProps> = ({ data }) => {
    return (
        <ul>
            {data.map(node => (
                <TreeNode key={node.id} node={node} />
            ))}
        </ul>
    );
};

export default TreeView;