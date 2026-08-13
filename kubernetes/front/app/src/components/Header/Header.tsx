import Marquee, { MarqueeProps } from "react-fast-marquee";
import { useSocket } from "../../hook";
import { averageReducer } from "../../utils";
import "./Header.css";

function Header() {
  // Socket handling
  const cryptoData = useSocket();

  const settings: MarqueeProps = {
    pauseOnHover: true,
    autoFill: true,
    speed: 75,
  };

  return (
    <header className="header-root">
      <h1>Crypto Viz </h1>
      <Marquee className="crypto-carroussel" {...settings}>
        {cryptoData.map((crypto, index) => {
          const value = averageReducer(crypto.values);

          return (
            <p
              className="crypto-data"
              key={`carroussel-${crypto.symbol}-${index}`}
            >
              <b className="crypto-symbol">{crypto.symbol} :</b>
              <span>{value.toFixed(2)} €</span>
            </p>
          );
        })}
      </Marquee>
    </header>
  );
}

export { Header };
