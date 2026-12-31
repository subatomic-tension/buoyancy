import { type FC } from 'react';
import { useNavigate, useParams } from 'react-router';

interface ErrorDetails {
  title: string;
  message: string;
}

const ERROR_MESSAGES: Record<string, ErrorDetails> = {
  '400': {
    title: '400 - Bad Request',
    message:
      'The request could not be understood or was missing required parameters.',
  },
  '401': {
    title: '401 - Unauthorized',
    message: 'You need to log in to access this page.',
  },
  '403': {
    title: '403 - Forbidden',
    message: 'You do not have permission to view this page.',
  },
  '404': {
    title: '404 - Page Not Found',
    message: 'The page you are looking for does not exist or has been moved.',
  },
  '500': {
    title: '500 - Server Error',
    message: 'Something went wrong on our end. Please try again later.',
  },
};

const DEFAULT_ERROR: ErrorDetails = {
  title: 'Oops! Something went wrong.',
  message: 'An unexpected error has occurred. Please try again later.',
};

const ErrorPage: FC = () => {
  const navigate = useNavigate();
  const { errorCode } = useParams<{ errorCode?: string }>();

  const { title, message } =
    (errorCode && ERROR_MESSAGES[errorCode]) || DEFAULT_ERROR;

  return (
    <div className="flex flex-col items-center justify-center h-screen bg-gray-100 px-4 text-center">
      <h1 className="text-4xl font-bold text-red-600 mb-4">{title}</h1>
      <p className="text-lg text-gray-700 mb-8">{message}</p>
      <div className="flex items-center gap-4">
        <button
          className="px-6 py-3 bg-blue-600 text-white rounded hover:bg-blue-700 transition duration-300"
          onClick={() => navigate(-1)}
        >
          Go Back
        </button>
        <button
          className="px-6 py-3 bg-blue-600 text-white rounded hover:bg-blue-700 transition duration-300"
          onClick={() => navigate('/')}
        >
          Home
        </button>
      </div>
    </div>
  );
};

export default ErrorPage;
