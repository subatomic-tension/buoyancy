import { useState, useEffect } from 'react';
import { Events, WML } from '@wailsio/runtime';
import RecordControls from './RecordControls';

const wailsVersion = 'v3.0.0';

function Home() {
  const [time, setTime] = useState<string>('Listening for Time event...');
  useEffect(() => {
    Events.On('time', (timeValue: any) => {
      const full = timeValue.data;
      const compact = (full.match(/\d{1,2}:\d{2}:\d{2}/) || [full])[0];
      setTime(window.matchMedia('(max-width: 640px)').matches ? compact : full);
    });
    WML.Reload();
  }, []);

  return (
    <>
      <main className="container">
        <header className="brand"></header>
        <h1 className="title">
          <span className="title-accent">Buoyancy + </span>React
        </h1>
        <p className="subtitle">
          Stream your sessions and upload straight to wherever you post!
        </p>
        <RecordControls />
      </main>

      <hr className="footer-divider" />
      <footer className="footer">
        <span className="footer-version">
          <span>{wailsVersion}</span>
        </span>
        <span className="footer-time">
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="10" />
            <polyline points="12 6 12 12 16 14" />
          </svg>
          <span>{time}</span>
        </span>
        <a
          className="footer-docs"
          data-wml-openURL="https://v3.wails.io"
          aria-label="Wails documentation"
        >
          Docs
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <line x1="7" y1="17" x2="17" y2="7" />
            <polyline points="7 7 17 7 17 17" />
          </svg>
        </a>
      </footer>
    </>
  );
}

export default Home;
