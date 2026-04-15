'use client'

export default function Home() {
  return (
    <div className="min-h-screen bg-gray-100">

      {/* Topbar */}
      <header className="w-full bg-white border-b border-gray-200 shadow-sm">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">

          <h1 className="text-lg font-semibold text-gray-800">
            GoFoundryX
          </h1>

          <nav className="flex gap-2">

            <button className="px-4 py-2 text-sm rounded-lg bg-gray-900 text-white hover:bg-gray-800 transition">
              Dashboard
            </button>

            <button className="px-4 py-2 text-sm rounded-lg bg-gray-100 text-gray-700 hover:bg-gray-200 transition">
              Usuários
            </button>

            <button className="px-4 py-2 text-sm rounded-lg bg-gray-100 text-gray-700 hover:bg-gray-200 transition">
              Relatórios
            </button>

            <button className="px-4 py-2 text-sm rounded-lg bg-gray-100 text-gray-700 hover:bg-gray-200 transition">
              Configurações
            </button>

          </nav>

        </div>
      </header>

      {/* Conteúdo */}
      <main className="max-w-6xl mx-auto px-6 py-10">
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-10">
          <h2 className="text-xl font-semibold text-gray-800">
            Bem-vindo ao sistema
          </h2>
          <p className="text-gray-500 mt-2">
            Selecione uma opção no menu superior para começar.
          </p>
        </div>
      </main>

    </div>
  )
}

