'use client'

import { useState } from 'react'

type LoginProps = {
  setIsLogged: (value: boolean) => void
}

const loginErrors: Record<number, string> = {
  20001: 'Requisição inválida',
  20002: 'Email e senha são obrigatórios',
  30001: 'Credenciais inválidas',
  30002: 'Conta inativa',
}

export default function Login({ setIsLogged }: LoginProps) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(false)

  const handleLogin = async () => {
    setLoading(true)
    setMessage('')

    try {
      const res = await fetch('http://127.0.0.1:8000/auth/users/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      })

      const data = await res.json()

      if (data.success === true && data.code === 0) {
        setMessage(data.message)
        setIsLogged(true)
        return
      }

      setMessage(loginErrors[data.code] || data.error || 'Erro desconhecido')

    } catch {
      setMessage('Erro de conexão com o servidor')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-gray-100 to-gray-200">

      <div className="w-full max-w-md bg-white/70 backdrop-blur-xl border border-gray-200 rounded-2xl shadow-xl p-8 space-y-6">

        <div className="text-center">
          <h1 className="text-2xl font-semibold text-gray-800">
            Bem-vindo de volta
          </h1>
          <p className="text-sm text-gray-500">
            Acesse sua conta
          </p>
        </div>

        <div className="space-y-4">

          <input
            className="w-full px-4 py-2.5 rounded-lg border border-gray-200 focus:ring-2 focus:ring-gray-300 outline-none"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />

          <input
            className="w-full px-4 py-2.5 rounded-lg border border-gray-200 focus:ring-2 focus:ring-gray-300 outline-none"
            type="password"
            placeholder="Senha"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />

          <button
            onClick={handleLogin}
            disabled={loading}
            className="w-full py-2.5 rounded-lg bg-gray-900 text-white hover:bg-gray-800 transition disabled:opacity-60"
          >
            {loading ? 'Entrando...' : 'Entrar'}
          </button>

        </div>

        {message && (
          <p className="text-center text-sm text-red-500">
            {message}
          </p>
        )}

      </div>

    </div>
  )
}