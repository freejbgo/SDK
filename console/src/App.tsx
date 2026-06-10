import { Routes, Route, Navigate } from 'react-router-dom';
import Layout from './components/Layout';
import AdminLayout from './components/AdminLayout';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import Apps from './pages/Apps';
import SdkDownload from './pages/SdkDownload';
import Integration from './pages/Integration';
import Security from './pages/Security';
import Cdn from './pages/Cdn';
import EdgeNodes from './pages/EdgeNodes';
import AdminOverview from './pages/admin/Overview';
import AdminUsers from './pages/admin/Users';
import AdminApps from './pages/admin/Apps';
import AdminEvents from './pages/admin/Events';
import AdminSdkVersions from './pages/admin/SdkVersions';
import AdminEdges from './pages/admin/Edges';

function getUser() {
  try {
    return JSON.parse(localStorage.getItem('user') ?? '{}') as { role?: string };
  } catch {
    return {};
  }
}

function isAuthed() {
  return !!localStorage.getItem('token');
}

function CustomerRoute({ children }: { children: React.ReactNode }) {
  if (!isAuthed()) return <Navigate to="/login" />;
  if (getUser().role === 'admin') return <Navigate to="/admin" />;
  return <>{children}</>;
}

function AdminRoute({ children }: { children: React.ReactNode }) {
  if (!isAuthed()) return <Navigate to="/login" />;
  if (getUser().role !== 'admin') return <Navigate to="/" />;
  return <>{children}</>;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        path="/admin/*"
        element={
          <AdminRoute>
            <AdminLayout>
              <Routes>
                <Route path="/" element={<AdminOverview />} />
                <Route path="/users" element={<AdminUsers />} />
                <Route path="/apps" element={<AdminApps />} />
                <Route path="/events" element={<AdminEvents />} />
                <Route path="/sdk" element={<AdminSdkVersions />} />
                <Route path="/edges" element={<AdminEdges />} />
              </Routes>
            </AdminLayout>
          </AdminRoute>
        }
      />
      <Route
        path="/*"
        element={
          <CustomerRoute>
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
          </CustomerRoute>
        }
      />
    </Routes>
  );
}
