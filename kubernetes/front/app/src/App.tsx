import { createContext, useEffect, useState } from "react";
import { DisplayCrypto } from "./pages";
import { Header } from "./components";
import "./App.css";

type CryptoVizContextProps = {
  ws: WebSocket | undefined;
};

const CryptoVizContext = createContext<CryptoVizContextProps>({
  ws: undefined,
});

function App() {
  const [ws, setWs] = useState<WebSocket>();

  // Set WebSocket connexion
  // useEffect(() => {
  //   const ws = new WebSocket("ws://backend.default.svc.cluster.local:8000/ws");

  //   ws.onopen = () => {
  //     console.log("Connection to ws server OK");
  //   };

  //   setWs(ws);

  //   return () => ws.close();
  // }, []);

  useEffect(() => {
    const ws = new WebSocket("http://192.168.56.110:8000/ws");
  
    ws.onopen = () => {
      console.log("[WebSocket] Connection established");
      ws.send(JSON.stringify({ action: "ping" })); // Envoi d'un message de test
    };
  
    ws.onmessage = (event) => {
      console.log("[WebSocket] Message received:", event.data);
    };
  
    ws.onclose = (event) => {
      console.log("[WebSocket] Connection closed:", event.reason);
    };
  
    ws.onerror = (error) => {
      console.error("[WebSocket] Error:", error);
    };
  
    setWs(ws);
  
    return () => {
      console.log("[WebSocket] Cleaning up connection");
      ws.close();
    };
  }, []);

  return (
    <div id="root">
      <CryptoVizContext.Provider value={{ ws }}>
        <Header />
        <DisplayCrypto />
      </CryptoVizContext.Provider>
    </div>
  );
}

export { CryptoVizContext };
export default App;



