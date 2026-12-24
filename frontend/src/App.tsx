import QuickClipboard from "@/features/clipboard/components/QuickClipboard";
import { ThemeProvider } from "@/lib/theme";
import { MainWindow } from "@/windows/MainWindow";
import "./style.css";

function App() {
  return (
    <ThemeProvider>
      {window.location.hash === "#/quick" ? <QuickClipboard /> : <MainWindow />}
    </ThemeProvider>
  );
}

export default App;
