import { createElement, type ComponentType } from 'react';
import { useNavigate, type NavigateFunction } from 'react-router';

export interface WithNavigateProps {
  navigate: NavigateFunction;
}

function withNavigate<P extends WithNavigateProps>(
  WrappedComponent: ComponentType<P>,
) {
  const ComponentWithNavigate = (props: Omit<P, keyof WithNavigateProps>) => {
    const navigate = useNavigate();

    return createElement(WrappedComponent, {
      ...props,
      navigate,
    } as P);
  };

  ComponentWithNavigate.displayName = `withNavigate(${
    WrappedComponent.displayName || WrappedComponent.name || 'Component'
  })`;

  return ComponentWithNavigate;
}

export default withNavigate;
