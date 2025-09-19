import React, { useEffect, useState } from 'react';
import { useAuthStore } from '@/stores/auth';
import { apiService } from '@/services/api';

export const AuthDebugger: React.FC = () => {
  const { user, token, isLoading, error } = useAuthStore();
  const [debugInfo, setDebugInfo] = useState({
    localStorageToken: '',
    localStorageUser: '',
    apiBaseUrl: '',
    currentUrl: '',
    userAgent: '',
    timestamp: '',
  });

  useEffect(() => {
    const updateDebugInfo = () => {
      setDebugInfo({
        localStorageToken: localStorage.getItem('token') || 'null',
        localStorageUser: localStorage.getItem('user') || 'null',
        apiBaseUrl: import.meta.env.VITE_API_BASE || 'default',
        currentUrl: window.location.href,
        userAgent: navigator.userAgent,
        timestamp: new Date().toISOString(),
      });
    };

    updateDebugInfo();
    const interval = setInterval(updateDebugInfo, 5000);
    return () => clearInterval(interval);
  }, []);

  const testAuth = async () => {
    try {
      console.log('Testing authentication...');
      const user = await apiService.getMe();
      console.log('Auth test successful:', user);
      alert('Authentication test successful!');
    } catch (error: any) {
      console.error('Auth test failed:', error);
      alert(`Auth test failed: ${error.response?.data?.error?.message || error.message}`);
    }
  };

  if (!import.meta.env.DEV) {
    return null; // Only show in development
  }

  return (
    <div className="fixed bottom-4 right-4 bg-black text-green-400 p-4 rounded-lg shadow-lg max-w-md max-h-96 overflow-auto font-mono text-xs z-50">
      <div className="flex justify-between items-center mb-2">
        <h3 className="text-sm font-bold">Auth Debugger</h3>
        <button
          onClick={testAuth}
          className="bg-green-600 text-white px-2 py-1 rounded text-xs hover:bg-green-700"
        >
          Test Auth
        </button>
      </div>
      
      <div className="space-y-1">
        <div><strong>Token:</strong> {token ? 'Present' : 'Missing'}</div>
        <div><strong>User:</strong> {user ? user.username : 'null'}</div>
        <div><strong>Loading:</strong> {isLoading ? 'Yes' : 'No'}</div>
        <div><strong>Error:</strong> {error || 'None'}</div>
        <div><strong>LocalStorage Token:</strong> {debugInfo.localStorageToken}</div>
        <div><strong>LocalStorage User:</strong> {debugInfo.localStorageUser}</div>
        <div><strong>API Base:</strong> {debugInfo.apiBaseUrl}</div>
        <div><strong>Current URL:</strong> {debugInfo.currentUrl}</div>
        <div><strong>Timestamp:</strong> {debugInfo.timestamp}</div>
      </div>
    </div>
  );
};
