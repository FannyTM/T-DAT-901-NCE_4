import { useEffect, useMemo, useState } from "react";
import { useSocket } from "../../hook";
import { Line } from "react-chartjs-2";
import _ from "lodash";
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
} from "chart.js/auto";

import "./DisplayCrypto.css";
import { averageReducer } from "../../utils";
import { CryptoData, SourceValue } from "../../models";

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
);

type Modifiy<T, K extends keyof T, U> = Omit<T, K> & {
  [P in K]: U;
};

type NewSourceValue = Omit<SourceValue, "value"> & { value: number[] };

type CryptoHistory = Modifiy<CryptoData, "values", NewSourceValue[]>;

const MAX_CHART_DISPLAY_ELEMENT = 180;
const LINE_CHART_COLORS = ["#009876", "#D06868"];

function DisplayCrypto() {
  const [selectedCrypto, setSelectedCrypto] = useState<string>("");
  const [history, setHistory] = useState<CryptoHistory[]>([]);

  /* DATA */
  // Socket handling
  const currentCryptoData = useSocket();

  // Get history on page loading
  useEffect(() => {
    // fetch("/api/historical")
      fetch("http://192.168.56.110:8000/historical")
      .then((res) => res.json())
      .then((json: CryptoHistory[]) => {
        setSelectedCrypto(json[0].symbol);
        setHistory(json);
      })
      .catch((err) => console.log("----> Error while getting history", err));
  }, []);

  // Update when incoming current data on ws.
  useEffect(() => {
    if (history.length === 0) return;

    const historyClone = _.cloneDeep(history);

    const newHistory = historyClone?.map((crypto) => {
      const newValues = crypto.values.map((valuesEl) => {
        const valueClone = _.cloneDeep(valuesEl.value);
        // Get new value by crypto and by source
        const val = currentCryptoData
          .find((el) => el.symbol === crypto.symbol)
          ?.values.find((el) => el.source === valuesEl.source)?.value;

        // Add new received value
        if (val) valueClone.push(val);

        // Limit history number
        if (valueClone.length > MAX_CHART_DISPLAY_ELEMENT) valueClone.shift();

        return {
          source: valuesEl.source,
          value: valueClone,
        };
      });

      const newFeeling = currentCryptoData.find(
        (el) => el.symbol === crypto.symbol
      )?.feeling;

      return {
        name: crypto.name,
        symbol: crypto.symbol,
        feeling: newFeeling || 0,
        values: newValues,
      };
    });

    if (newHistory) setHistory(newHistory);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [currentCryptoData]);

  /* DISPLAY */
  // Set selectedCryptoData.
  const selectedCryptoData = useMemo(
    () => history?.find((crypto) => crypto.symbol === selectedCrypto),
    [selectedCrypto, history]
  );

  // Compute Char data.
  const [lineChartData, lineChartOptions] = useMemo(() => {
    const currentSlice = selectedCryptoData?.values;
    const labels = currentSlice?.[0].value.map((_, index) => index);
    const max = Math.max(
      ...(currentSlice?.map((slice) => Math.max(...(slice.value || [100]))) || [
        100,
      ])
    );

    const min = Math.min(
      ...(currentSlice?.map((slice) => Math.min(...(slice.value || [0]))) || [
        0,
      ])
    );

    const lineChartData = {
      labels: labels || [],
      datasets:
        currentSlice?.map((crypto, index) => ({
          label: crypto.source,
          data: crypto.value,
          borderColor: LINE_CHART_COLORS[index],
          backgroundColor: LINE_CHART_COLORS[index],
          borderWidth: 1,
          pointRadius: crypto.value.map(() => 1),
        })) || [],
    };

    const lineChartOptions = {
      responsive: true,
      animation: {
        duration: 0,
      },
      scales: {
        y: {
          beginAtZero: false,
          min: min,
          max,
          ticks: {
            stepSize: 10,
          },
        },
      },
    };

    return [lineChartData, lineChartOptions];
  }, [selectedCryptoData]);

  /* RENDER */
  return (
    <section className="crypto-root">
      <div className="crypto-select">
        <select
          name="crypto"
          onChange={(e) => setSelectedCrypto(e.target.value)}
        >
          {history.map((currentCrypto, index) => (
            <option
              value={currentCrypto.symbol}
              key={`select-${currentCrypto.symbol}-${index}`}
            >
              {currentCrypto.symbol}
            </option>
          ))}
        </select>
      </div>
      <h2>
        {selectedCryptoData?.name} ({selectedCryptoData?.symbol})
      </h2>
      <div className="crypto-grid">
        <div className="crypto-grid-item current">
          <h3>Actuelle</h3>
          <div>
            <b>
              {selectedCryptoData
                ? averageReducer(
                    selectedCryptoData?.values.map((currentCrypto) => ({
                      value:
                        currentCrypto.value[currentCrypto.value.length - 1],
                    })) as CryptoData["values"]
                  )
                : 0}{" "}
              €
            </b>
          </div>
        </div>
        <div className="crypto-grid-item feeling">
          <h3>Indice de confiance :</h3>
          <div
            style={{
              color: (selectedCryptoData?.feeling || 0) > 2 ? "green" : "red",
            }}
          >
            <b>{selectedCryptoData?.feeling}</b>
          </div>
        </div>
        <div className="crypto-grid-item history">
          <Line options={lineChartOptions} data={lineChartData} />
        </div>
      </div>
    </section>
  );
}

export { DisplayCrypto };
