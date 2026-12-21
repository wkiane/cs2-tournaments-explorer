import { Route, Routes } from 'react-router-dom';
import Layout from './components/Layout';
import HomePage from './pages/HomePage';
import MatchesPage from './pages/MatchesPage';
import StandingsPage from './pages/StandingsPage';
import ChatPage from './pages/ChatPage';
import TeamPage from './pages/TeamPage';

export default function App() {
  return (
    <Routes>
      <Route path="/status" element={<HomePage />} />
      <Route element={<Layout />}>
        <Route path="/" element={<StandingsPage />} />
        <Route path="/events/:slug" element={<StandingsPage />} />
        <Route path="/matches" element={<MatchesPage />} />
        <Route path="/chat" element={<ChatPage />} />
        <Route path="/chat/:id" element={<ChatPage />} />
        <Route path="/teams/:slug" element={<TeamPage />} />
      </Route>
    </Routes>
  );
}
