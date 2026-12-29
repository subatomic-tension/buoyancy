import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import App from './App';
import ErrorBoundary from './shared/error-boundary/error-boundary';

const logError =
  (type: string) => (error: unknown, errorInfo: React.ErrorInfo) => {
    // TODO: Implement error logging
    // Services.logError(error, errorInfo);
    console.error(`${type} error:`, error, errorInfo);
  };

createRoot(document.getElementById('root') as HTMLElement, {
  onCaughtError: logError('Caught'),
  onUncaughtError: logError('Uncaught'),
}).render(
  <StrictMode>
    <ErrorBoundary>
      <App />
    </ErrorBoundary>
  </StrictMode>,
);
