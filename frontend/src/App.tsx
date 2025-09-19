import { useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { useAuthStore } from '@/stores/auth';
import { useChatStore } from '@/stores/chat';
import { setupWebSocketHandlers } from '@/stores/chat';
import { wsService } from '@/services/websocket';
import { LandingPage } from '@/pages/LandingPage';
import { LoginPage } from '@/pages/LoginPage';
import { RegisterPage } from '@/pages/RegisterPage';
import { ChatPage } from '@/pages/ChatPage';
import { ProtectedRoute } from '@/components/ProtectedRoute';
import { LoadingSpinner } from '@/components/LoadingSpinner';

function App() {
  const { user, token, checkAuth, isLoading } = useAuthStore();

  useEffect(() => {
    checkAuth();
  }, [checkAuth]);

  useEffect(() => {
    if (token && user) {
      setupWebSocketHandlers();
      
      // Set up connection status handlers
      wsService.setOnOpen(() => {
        console.log('WebSocket connected - updating store');
        useChatStore.getState().setConnected(true);
        wsService.joinRoom('public');
      });
      
      wsService.setOnClose(() => {
        console.log('WebSocket disconnected - updating store');
        useChatStore.getState().setConnected(false);
      });
      
      wsService.setOnError((error) => {
        console.error('WebSocket error:', error);
        useChatStore.getState().setConnected(false);
        useChatStore.getState().setError('WebSocket connection failed');
      });
      
      wsService.connect(token);
    }

    return () => {
      wsService.disconnect();
      useChatStore.getState().setConnected(false);
    };
  }, [token, user]);

  if (isLoading) {
    return <LoadingSpinner />;
  }

  return (
    <Router>
      <div className="min-h-screen bg-gradient-to-br from-primary-50 to-secondary-50">
        <Routes>
          <Route path="/" element={<LandingPage />} />
          <Route path="/login" element={!user ? <LoginPage /> : <Navigate to="/chat" />} />
          <Route path="/register" element={!user ? <RegisterPage /> : <Navigate to="/chat" />} />
          <Route
            path="/chat"
            element={
              <ProtectedRoute>
                <ChatPage />
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" />} />
        </Routes>
        {/* <AuthDebugger /> */}
      </div>
    </Router>
  );
}

export default App;
