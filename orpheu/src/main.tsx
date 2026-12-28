import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import PlayWindowView from "./components/PlayWindowView";
import "./index.css";

const isPlayWindow = window.location.pathname.startsWith("/play");

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    {isPlayWindow ? <PlayWindowView /> : <App />}
  </React.StrictMode>,
);
