'use client';

import { useState, useEffect } from 'react';

const API_BASE = 'http://localhost:8080';
const PROTECTED_DATA_ENDPOINT = `${API_BASE}/api/data`;
const LOGIN_ENDPOINT = `${API_BASE}/login`;
const LOGOUT_ENDPOINT = `${API_BASE}/logout`;

const StatusPill = ({ isAuthenticated }: { isAuthenticated: boolean }) => (
  <div
    className={`px-4 py-1 text-sm font-medium rounded-full ${
      isAuthenticated
        ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300'
        : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300'
    }`}
  >
    {isAuthenticated ? 'Authenticated (Session Active)' : 'Unauthorized (No Session)'}
  </div>
);

export default function AuthTestPage() {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchStatus = async () => {
    setLoading(true);
    setError(null);
    setData(null);

    try {
      const response = await fetch(PROTECTED_DATA_ENDPOINT, {
        method: 'GET',
        credentials: 'include', // Required to send session cookie
      });

      if (response.ok) {
        const json = await response.json();
        setIsAuthenticated(true);
        setData(json);
      } else if (response.status === 401) {
        setIsAuthenticated(false);
        setData(null);
      } else {
        setError(`API Error: ${response.status} ${response.statusText}`);
      }
    } catch (e) {
      const message = e instanceof Error ? e.message : 'Unknown error';
      setError(`Network Error: ${message}. Ensure your Go server is running on ${API_BASE}`);
      setIsAuthenticated(false);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchStatus();
  }, []);

  const handleLogout = async () => {
    setLoading(true);
    try {
      await fetch(LOGOUT_ENDPOINT, {
        method: 'POST',
        credentials: 'include',
      });
    } catch (e) {
      console.error('Logout network error:', e);
    } finally {
      await fetchStatus();
    }
  };

  const handleLogin = () => {
    const form = document.getElementById('loginForm') as HTMLFormElement;
    form?.submit();
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-zinc-50 font-sans dark:bg-black p-4 sm:p-8">
      <div className="w-full max-w-4xl bg-white dark:bg-zinc-900 shadow-xl rounded-xl p-8 sm:p-12 space-y-8">
        <h1 className="text-4xl font-extrabold text-black dark:text-zinc-50 tracking-tight border-b pb-4 border-zinc-200 dark:border-zinc-800">
          Keycloak BFF Test Client
        </h1>

        <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
          <h2 className="text-xl font-semibold text-zinc-700 dark:text-zinc-300">Current Status:</h2>
          <StatusPill isAuthenticated={isAuthenticated} />
        </div>

        <div className="flex flex-col sm:flex-row gap-4 pt-4 border-t border-zinc-100 dark:border-zinc-800">
          <button
            onClick={handleLogin}
            disabled={isAuthenticated || loading}
            className={`flex h-12 items-center justify-center gap-2 rounded-full px-6 text-white font-medium transition-colors 
            ${isAuthenticated || loading ? 'bg-indigo-300 cursor-not-allowed' : 'bg-indigo-600 hover:bg-indigo-700'}`}
          >
            {loading ? 'Checking...' : 'Login (Redirect to Keycloak)'}
          </button>

          <button
            onClick={handleLogout}
            disabled={!isAuthenticated || loading}
            className={`flex h-12 items-center justify-center gap-2 rounded-full px-6 text-zinc-700 dark:text-zinc-300 border border-zinc-300 transition-colors 
            ${!isAuthenticated || loading ? 'bg-zinc-100 cursor-not-allowed' : 'hover:bg-zinc-200 dark:hover:bg-zinc-700'}`}
          >
            Logout
          </button>

          <button
            onClick={fetchStatus}
            className="flex h-12 items-center justify-center gap-2 rounded-full px-6 text-indigo-600 border border-indigo-600 hover:bg-indigo-50 dark:hover:bg-indigo-900 transition-colors"
          >
            {loading ? 'Fetching...' : 'Refresh Status'}
          </button>
        </div>

        <div className="pt-6 space-y-4">
          <h3 className="text-lg font-bold text-zinc-800 dark:text-zinc-100">
            Protected API Data ({PROTECTED_DATA_ENDPOINT})
          </h3>

          {loading && <p className="text-zinc-500 dark:text-zinc-400">Loading status...</p>}

          {error && (
            <pre className="bg-red-50 dark:bg-red-950 p-4 rounded-lg text-red-600 dark:text-red-300 whitespace-pre-wrap">
              {error}
            </pre>
          )}

          {data && (
            <pre className="bg-zinc-100 dark:bg-zinc-800 p-4 rounded-lg text-black dark:text-zinc-50 whitespace-pre-wrap text-sm">
              {JSON.stringify(data, null, 2)}
            </pre>
          )}

          {!isAuthenticated && !loading && !error && (
            <p className="text-zinc-500 dark:text-zinc-400 italic">
              Access denied. Log in to view protected data.
            </p>
          )}
        </div>

        <form id="loginForm" method="POST" action={LOGIN_ENDPOINT} target="_self" className="hidden" />
      </div>
    </div>
  );
}
