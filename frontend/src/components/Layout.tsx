import { NavLink, Outlet, useLocation } from 'react-router-dom';

const link = ({ isActive }: { isActive: boolean }) =>
  `px-3 py-2 font-display text-lg font-bold tracking-wide focus-visible:outline-2 focus-visible:outline-gold ${
    isActive ? 'border-b-2 border-gold text-white' : 'border-b-2 border-transparent text-mist hover:text-white'
  }`;

export default function Layout() {
  const wide = useLocation().pathname.startsWith('/chat');
  return (
    <div className="min-h-screen bg-arena font-sans text-white">
      <header className="border-b border-line">
        <nav aria-label="Principal" className="mx-auto flex max-w-4xl items-center gap-2 px-4">
          <span className="mr-4 py-3 font-display text-2xl font-extrabold text-gold">CS2 Majors</span>
          <NavLink to="/" end className={link}>Classificação</NavLink>
          <NavLink to="/matches" className={link}>Partidas</NavLink>
          <NavLink to="/chat" className={link}>Chat</NavLink>
        </nav>
      </header>
      <main className={`mx-auto px-4 py-8 ${wide ? 'max-w-6xl' : 'max-w-4xl'}`}>
        <Outlet />
      </main>
    </div>
  );
}
