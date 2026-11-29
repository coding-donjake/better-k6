import parameters from "k6/x/parameters";
import { check } from "k6";

parameters.loadParameter("users", "./data/users.csv");
parameters.loadParameter("products", "./data/products.csv");

export const options = {
  scenarios: {
    first: { executor: "shared-iterations", vus: 5, iterations: 50 },
    second: { executor: "shared-iterations", vus: 5, iterations: 50 },
  },
  thresholds: { checks: ["rate==1"] },
};

export default function () {
  const user = parameters.getParameterData("users");
  const product = parameters.getParameterData("products");
  const entry = parameters.applyVariables({ ...user, ...product }, {
    url: "https://example.com/<!var-PRODUCT_ID>",
    body: { username: "<!var-USERNAME>", id: "<!var-USER_ID>" },
  });
  check(entry, {
    "leading zeros preserved": () => /^\d{5}$/.test(entry.body.id),
    "variables applied": () => entry.body.username === user.USERNAME && entry.url.endsWith(product.PRODUCT_ID),
  });
  console.log(`Allocated user=${user.USER_ID} product=${product.PRODUCT_ID}`);
}

export function teardown() {
  if (parameters.getIndex("users") !== 100 || parameters.getIndex("products") !== 100) {
    throw new Error("Unexpected allocation count");
  }
}
