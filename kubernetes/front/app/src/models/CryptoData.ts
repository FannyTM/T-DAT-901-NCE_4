type SourceValue = {
  source: string;
  value: number;
};

type CryptoData = {
  name: string;
  symbol: string;
  values: SourceValue[];
  feeling: number;
};

type CryptoFeelings = Record<string, number>;

export type { CryptoData, SourceValue, CryptoFeelings };
