import { Routes, Route, Navigate } from 'react-router';
import Home from '@pages/home';
import ErrorPage from '@pages/error-page';

const AppRoutes = () => (
  <Routes>
    <Route path="/" element={<Home />} />
    <Route path="/error/:errorCode" element={<ErrorPage />} />
    <Route path="*" element={<Navigate to="/error/404" replace />} />
  </Routes>
);

export default AppRoutes;
