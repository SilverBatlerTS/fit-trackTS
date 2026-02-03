import React from 'react'
import MapView from './pages/MapView'
import Login from './components/Auth/Login'
import Register from './components/Auth/Register'
import { AuthProvider, useAuth } from './context/AuthContext'

function AppContent() {
  const { isAuthenticated, logout } = useAuth()

  return (
    <div style={{height: '100vh', display: 'flex', flexDirection: 'column'}}>
      <header style={{padding: '8px 12px', background: '#0f172a', color: 'white', display: 'flex', alignItems: 'center', justifyContent: 'space-between'}}>
        <h1 style={{margin: 0}}>FitTrack</h1>
        {isAuthenticated && (
          <button onClick={logout} style={{background: '#ff4444', border: 'none', padding: '8px 12px', borderRadius: '4px', color: 'white', cursor: 'pointer'}}>
            Logout
          </button>
        )}
      </header>
      <main style={{flex: 1, display: 'flex'}}>
        <aside style={{width: 320, borderRight: '1px solid #e6e6e6', padding: 12, overflow: 'auto', background: '#f9fafb'}}>
          {!isAuthenticated ? (
            <>
              <Login />
              <hr style={{margin: '16px 0'}} />
              <Register />
            </>
          ) : (
            <div style={{padding: '12px', textAlign: 'center', color: '#666'}}>
              ✓ Authenticated
            </div>
          )}
        </aside>
        <section style={{flex: 1}}>
          {isAuthenticated ? <MapView /> : <div style={{padding: 20, textAlign: 'center', color: '#999'}}>Please log in to use the app</div>}
        </section>
      </main>
    </div>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  )
}
