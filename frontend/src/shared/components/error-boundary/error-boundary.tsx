import { Component, ErrorInfo, ReactNode } from 'react';
import withNavigate, { WithNavigateProps } from '@shared/hoc/withNavigate';

interface Props extends WithNavigateProps {
  children?: ReactNode;
  fallback?: ReactNode;
}

interface State {
  hasError: boolean;
}

class ErrorBoundary extends Component<Props, State> {
  state: State = {
    hasError: false,
  };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    // TODO: Implement error logging
    // Services.logError(error, errorInfo);
    console.error('Uncaught error:', error, errorInfo);
    // navigate to error page with error code
    this.props.navigate(`/error`);
  }

  render() {
    if (this.state.hasError) {
      return this.props.fallback ?? <h1>Something went wrong...!!!</h1>;
    }

    return this.props.children;
  }
}

export default withNavigate(ErrorBoundary);
