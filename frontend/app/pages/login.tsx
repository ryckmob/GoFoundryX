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
    <div className="min-h-screen flex flex-col justify-center px-6 py-12 lg:px-8 bg-gray-900">
      
      <div className="sm:mx-auto sm:w-full sm:max-w-sm text-center">
        <img
          src="https://tailwindcss.com/plus-assets/img/logos/mark.svg?color=indigo&shade=500"
          alt="logo"
          className="mx-auto h-10 w-auto"
        />

        <h2 className="mt-10 text-2xl font-bold tracking-tight text-white">
          Sign in to your account
        </h2>
      </div>

      <div className="mt-10 sm:mx-auto sm:w-full sm:max-w-sm">
        
        <div className="space-y-6">

          <div>
            <label className="block text-sm font-medium text-gray-100">
              Email address
            </label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="mt-2 block w-full rounded-md bg-white/5 px-3 py-2 text-white outline outline-1 outline-white/10 placeholder:text-gray-500 focus:outline-indigo-500"
            />
          </div>

          <div>
            <div className="flex items-center justify-between">
              <label className="block text-sm font-medium text-gray-100">
                Password
              </label>
              <a href="#" className="text-sm font-semibold text-indigo-400 hover:text-indigo-300">
                Forgot password
              </a>
            </div>

            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="mt-2 block w-full rounded-md bg-white/5 px-3 py-2 text-white outline outline-1 outline-white/10 placeholder:text-gray-500 focus:outline-indigo-500"
            />
          </div>

          <button
            onClick={handleLogin}
            disabled={loading}
            className="w-full rounded-md bg-indigo-500 px-3 py-2 text-sm font-semibold text-white hover:bg-indigo-400 disabled:opacity-60"
          >
            {loading ? 'Entrando' : 'Sign in'}
          </button>

        </div>

        {/* bloco fixo para evitar "pulo" do layout */}
        <div className="mt-6 min-h-[24px] flex items-center justify-center">
          <p className="text-center text-sm text-red-400">
            {message}
          </p>
        </div>

        <p className="mt-10 text-center text-sm text-gray-400">
          Not a member
          <a href="#" className="ml-1 font-semibold text-indigo-400 hover:text-indigo-300">
            Start free trial
          </a>
        </p>

      </div>
    </div>
  )
}