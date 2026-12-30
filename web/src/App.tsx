import EffectPage from "./pages/EffectPage";
import HomePage from "./pages/HomePage";

export default function App() {
  const effect = window.location.pathname.match(/^\/effect\/([0-9a-fA-F]{16})\/?$/);
  if (window.location.pathname.startsWith("/effect/")) {
    return <EffectPage code={effect ? effect[1].toLowerCase() : null} />;
  }
  return <HomePage />;
}
