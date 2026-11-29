import correlation from "k6/x/correlation";
import parameters from "k6/x/parameters";
import { check } from "k6";

export const options = { vus: 1, iterations: 1, thresholds: { checks: ["rate==1"] } };

export default function () {
  const response = '<session>ABC123</session><product>100</product><product>50001</product>';
  const variables = correlation.extractValues(response, {
    SESSION_ID: { left: "<session>", right: "</session>" },
    PRODUCT_ID: { left: "<product>", right: "</product>", occurrence: 2 },
  });
  variables.TOKEN = correlation.extractRegex("token=XYZ", "token=(\\w+)");
  variables.CODE = correlation.extractBetween("<code>007</code>", "<code>", "</code>");
  const entry = parameters.applyVariables(variables, { body: "<!var-SESSION_ID>/<!var-PRODUCT_ID>/<!var-CODE>" });
  check(entry, { "correlation applied": () => entry.body === "ABC123/50001/007" && variables.TOKEN === "XYZ" });
}
