import { useContext, useState, useEffect } from "react";
import { CryptoData } from "../../models";
import { CryptoVizContext } from "../../App";

function useSocket() {
  const [message, setMessage] = useState<CryptoData[]>([]);

  const { ws } = useContext(CryptoVizContext);

  useEffect(() => {
    // Check if ws connexion established.
    if (!ws) return;

    // Event handler
    const handleMessage = (event: MessageEvent<string>) => {
      const msg = event.data;
      const data: CryptoData[] = JSON.parse(msg);

      setMessage(data);
    };

    // Handle ws message
    ws.addEventListener("message", handleMessage);

    // Clean event listener;
    return () => ws?.removeEventListener("message", handleMessage);
  }, [ws]);

  return message;
}

export { useSocket };
