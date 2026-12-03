import { Navigate, Route, Routes } from 'react-router-dom'
import Landing from './pages/Landing'
import Research from './pages/Research'
import DesktopApp from './desktop/DesktopApp'
import MobileApp from './mobile/MobileApp'

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Landing />} />
      <Route path="/desktop" element={<div className="h-screen"><DesktopApp /></div>} />
      <Route path="/mobile" element={<MobileApp />} />
      <Route path="/research" element={<Research />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
