import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { Layout } from './components/Layout';
import { EventList } from './components/EventList';
import { Statistics } from './components/Statistics';
import { ErrorBoundary } from './components/ErrorBoundary';
import { ToastContainer } from './components/Toast';
import { useToast } from './hooks/useToast';
import './App.css';

function AppContent() {
  const { toasts, removeToast } = useToast();

  return (
    <>
      <div className="App">
        <Layout>
          <ErrorBoundary>
            <Routes>
              <Route path="/" element={<Navigate to="/events" replace />} />
              <Route path="/events" element={<EventList />} />
              <Route path="/statistics" element={<Statistics />} />
            </Routes>
          </ErrorBoundary>
        </Layout>
      </div>
      <ToastContainer toasts={toasts} onRemove={removeToast} />
    </>
  );
}

function App() {
  return (
    <Router>
      <ErrorBoundary>
        <AppContent />
      </ErrorBoundary>
    </Router>
  );
}

export default App;
