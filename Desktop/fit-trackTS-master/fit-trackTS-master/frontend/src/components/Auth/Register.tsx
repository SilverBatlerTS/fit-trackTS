import React, { useState } from 'react'
import { useAuth } from '../../context/AuthContext'

export default function Register() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [username, setUsername] = useState('')
  const { register, loading, error } = useAuth()

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await register(email, password, username)
      setEmail('')
      setPassword('')
      setUsername('')
    } catch (err) {
      // Error is handled by context
    }
  }

  return (
    <form onSubmit={submit} style={{padding: 12}}>
      <h3 style={{margin: '0 0 12px 0'}}>Register</h3>
      {error && <div style={{color: '#c00', fontSize: '12px', marginBottom: 8}}>{error}</div>}
      <div style={{marginBottom: 8}}>
        <label style={{display: 'block', fontSize: '12px', marginBottom: 4}}>Username</label>
        <input 
          type="text"
          value={username} 
          onChange={e => setUsername(e.target.value)}
          placeholder="3-100 chars"
          style={{width: '100%', padding: '6px', boxSizing: 'border-box', borderRadius: '4px', border: '1px solid #ddd'}}
        />
      </div>
      <div style={{marginBottom: 8}}>
        <label style={{display: 'block', fontSize: '12px', marginBottom: 4}}>Email</label>
        <input 
          type="email"
          value={email} 
          onChange={e => setEmail(e.target.value)}
          style={{width: '100%', padding: '6px', boxSizing: 'border-box', borderRadius: '4px', border: '1px solid #ddd'}}
        />
      </div>
      <div style={{marginBottom: 12}}>
        <label style={{display: 'block', fontSize: '12px', marginBottom: 4}}>Password</label>
        <input 
          type="password" 
          value={password} 
          onChange={e => setPassword(e.target.value)}
          style={{width: '100%', padding: '6px', boxSizing: 'border-box', borderRadius: '4px', border: '1px solid #ddd'}}
        />
      </div>
      <button 
        type="submit" 
        disabled={loading}
        style={{width: '100%', padding: '8px', background: loading ? '#ccc' : '#00aa00', color: 'white', border: 'none', borderRadius: '4px', cursor: loading ? 'not-allowed' : 'pointer'}}
      >
        {loading ? 'Creating account...' : 'Register'}
      </button>
    </form>
  )
}
