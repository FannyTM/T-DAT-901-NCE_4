import { CryptoData } from "../../models";

function averageReducer(data: CryptoData["values"]) {
  if (!data || data.length === 0) return 0;

  return (
    Math.round(
      (data.reduce((cur, acc) => cur + acc.value, 0) / data.length) * 100
    ) / 100
  );
}

export { averageReducer };
