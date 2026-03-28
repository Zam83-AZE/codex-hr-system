import React from 'react';
import { BrowserRouter as Router, Route, Switch } from 'react-router-dom';
import Dashboard from './pages/Dashboard';
import CompanyTree from './pages/CompanyTree';
import CandidateDetail from './pages/CandidateDetail';
import LoginForm from './components/LoginForm';
import './styles/theme.css';

const App: React.FC = () => {
  return (
    <Router>
      <div className="App">
        <Switch>
          <Route path="/" exact component={Dashboard} />
          <Route path="/company-tree" component={CompanyTree} />
          <Route path="/candidate/:id" component={CandidateDetail} />
          <Route path="/login" component={LoginForm} />
        </Switch>
      </div>
    </Router>
  );
};

export default App;