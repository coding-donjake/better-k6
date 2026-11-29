import { check } from "k6";
import parameters from "k6/x/parameters";

parameters.loadParameter("products", "./data/products.json");
parameters.loadParameter("locations", "./data/locations.txt");
parameters.loadParameter("sheets", "./data/sheets.tsv");
parameters.loadParameter("inline", [{ SDIV: "60" }, { SDIV: "61" }]);

export const options = { vus: 1, iterations: 2, thresholds: { checks: ["rate==1"] } };
export default function () {
  const product = parameters.getParameterData("products");
  const location = parameters.getParameterData("locations");
  const sheet = parameters.getParameterData("sheets");
  const division = parameters.getParameterData("inline");
  check(null, {
    "JSON": () => product.PRODUCT_ID === ["00001", "00002"][__ITER],
    "TXT": () => location === ["0011", "0012"][__ITER],
    "TSV": () => sheet.LOC === location,
    "inline": () => division.SDIV === ["60", "61"][__ITER],
  });
}
