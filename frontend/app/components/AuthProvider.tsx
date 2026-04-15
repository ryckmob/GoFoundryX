'use client'

import { useState } from 'react'
import Login from '../pages/login'

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [isLogged, setIsLogged] = useState(false)

  if (!isLogged) {
    return <Login setIsLogged={setIsLogged} />
  }

  return <>{children}</>
}