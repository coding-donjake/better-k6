import { check } from "k6";
import exec from "k6/execution";
import variables from "k6/x/variables";
import correlation from "k6/x/correlation";

export const options = {
  scenarios: {
    variables: { executor: "per-vu-iterations", vus: 3, iterations: 3 },
  },
  thresholds: { checks: ["rate==1"] },
};

export default function () {
  const id = exec.vu.idInTest;
  const iteration = exec.vu.iterationInScenario;
  const key = `VU_${id}`;

  check(null, {
    "iteration scope cleared automatically": () => !variables.has("TEMP", "iteration"),
    "VU scope retains previous iteration": () => variables.get("PREVIOUS", "vu") === (iteration || undefined),
    "shared scope retains previous iteration": () => variables.get(key, "shared") === (iteration || undefined),
  });

  variables.set("TEMP", "temporary");
  variables.set("PREVIOUS", iteration + 1, "vu");
  variables.set(key, iteration + 1, "shared");
  variables.set("ID", "shared", "shared");
  variables.set("ID", "vu", "vu");
  variables.setAll(correlation.extractValues("<id>0011</id>", { ID: { left: "<id>", right: "</id>" } }));

  check(variables.apply({ body: "<!var-ID>" }), {
    "iteration scope takes priority": (entry) => entry.body === "0011",
  });
  variables.remove("ID");
  check(null, { "VU scope takes priority over shared": () => variables.get("ID") === "vu" });
}
