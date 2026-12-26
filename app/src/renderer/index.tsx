import { createRoot } from "react-dom/client";
import { App } from "./App";
import { begin } from "./state";
import "./styles.css";

createRoot(document.getElementById("root") as HTMLElement).render(<App />);
void begin();
