import { Routes, Route, Navigate } from 'react-router-dom';
import Layout from './components/Layout';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import Apps from './pages/Apps';
import SdkDownload from './pages/SdkDownload';
import Integration from './pages/Integration';
import Security from './pages/Security';
import Cdn from './pages/Cdn';
import EdgeNodes from './pages/EdgeNodes';

function isAuthed() {
  return !!localStorage.getItem('token');
}

function PrivateRoute({ children }: { children: React.ReactNode }) {
  return isAuthed() ? <>{children}</> : <Navigate to="/login" />;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        path="/*"
        element={
          <PrivateRoute>
            <Layout>
              <Routes>
                <Route path="/" element={<Dashboard />} />
                <Route path="/apps" element={<Apps />} />
                <Route path="/cdn" element={<Cdn />} />
                <Route path="/edge" element={<EdgeNodes />} />
                <Route path="/sdk" element={<SdkDownload />} />
                <Route path="/integration" element={<Integration />} />
                <Route path="/security" element={<Security />} />
              </Routes>
            </Layout>
          </PrivateRoute>
        }
      />
    </Routes>
  );
}
