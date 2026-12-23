import QuickClipboard from "@/features/clipboard/components/QuickClipboard";
import { MainWindow } from "@/windows/MainWindow";
import "./style.css";

function App() {
  return window.location.hash === "#/quick" ? <QuickClipboard /> : <MainWindow />;
}

export default App;
