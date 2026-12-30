import { StrictMode } from 'react';
import { BrowserRouter } from 'react-router';
import AppRoutes from '@src/Routes';
import ErrorBoundary from '@shared/components/error-boundary';

function App() {
  return (
    <StrictMode>
      <BrowserRouter>
        <ErrorBoundary>
          <AppRoutes />
        </ErrorBoundary>
      </BrowserRouter>
    </StrictMode>
  );
}

export default App;
