
<div align="center">

# ⚡ Better K6

### Extended k6 for Advanced Performance Testing

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat-square&logo=go&logoColor=white)
![k6](https://img.shields.io/badge/k6-v1.0.0-7D64FF?style=flat-square&logo=k6&logoColor=white)
![JavaScript](https://img.shields.io/badge/JavaScript-Supported-F7DF1E?style=flat-square&logo=javascript&logoColor=black)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-blue?style=flat-square)
![Status](https://img.shields.io/badge/Status-Development-orange?style=flat-square)

A custom k6 extension designed to simplify performance testing through
shared parameter management, dynamic correlation, and persistent variables.

**One Executable · Native Modules · Thread-Safe Storage**

</div>

---

## 📖 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Project Structure](#-project-structure)
- [Installation and Build](#-installation-and-build)
- [Quick Start](#-quick-start)
- [Parameters Module](#-parameters-module)
- [Correlation Module](#-correlation-module)
- [Variables Module](#-variables-module)
- [Complete Example](#-complete-example)
- [Testing](#-testing)
- [Limitations](#-limitations)
- [Development Status](#-development-status)

---

## 🚀 Overview

Better K6 is a custom extension of Grafana k6 that introduces reusable
features commonly required in enterprise performance testing.

It is designed to eliminate the need for external parameter servers,
repetitive correlation logic, and manual variable management.

All production modules are implemented in Go and are designed to be
compiled directly into the Better K6 executable.

No external JavaScript helper modules, Node.js runtime, or additional
server processes are required when executing tests.

Better K6 retains the existing capabilities of standard k6 while
introducing additional native modules.

---

## ✨ Features

| Feature | Description |
| :--- | :--- |
| 📂 Multiple Parameter Sources | Supports CSV, JSON, TSV, TXT, and inline arrays. |
| 🧠 SharedArray | Uses native k6 shared array storage for parameter datasets. |
| 🔒 Thread-Safe Allocation | Prevents duplicate parameter indices across concurrent VUs. |
| 📦 Multiple Datasets | Load and consume multiple independent parameter datasets. |
| 🔄 Variable Replacement | Automatically replaces placeholders throughout transaction entries. |
| 🎯 Boundary Extraction | Extracts dynamic values using left and right boundaries. |
| 🔍 Regex Extraction | Extracts values using regular expressions. |
| 🧩 JSON Extraction | Extracts values from structured response objects. |
| 📝 Iteration Variables | Stores temporary variables for the current iteration. |
| 💾 VU Variables | Retains variables across iterations of the same VU. |
| 🌐 Shared Variables | Shares variables across VUs within the same process. |
| ⚡ Native Executable | Compiles all production modules into a single executable. |

---

## 📁 Project Structure

```text
better-k6/
├── modules/
│   ├── parameters.go
│   ├── correlation.go
│   └── variables.go
├── tests/
│   ├── data/
│   │   ├── users.csv
│   │   ├── products.csv
│   │   ├── products.json
│   │   ├── sheets.tsv
│   │   └── locations.txt
│   ├── parameters.js
│   ├── correlation.js
│   ├── variables.js
│   └── formats.js
├── .vscode/
│   └── settings.json
├── .gitattributes
├── .gitignore
├── betterk6.go
├── build.bat
├── go.mod
└── README.md
```

| File | Responsibility |
| :--- | :--- |
| `parameters.go` | Parameter loading, allocation, and variable replacement. |
| `correlation.go` | Dynamic response value extraction. |
| `variables.go` | Variable storage, lifecycle, and persistence. |
| `betterk6.go` | Registers the native extension packages. |
| `build.bat` | Builds the custom k6 executable. |
| `go.mod` | Defines Go dependencies. |
| `go.sum` | Dependency checksums generated during dependency resolution. |
| `tests/` | Module validation scripts and sample datasets. |

---

## 🛠 Installation and Build

### Prerequisites

Install the following development tools:

| Tool | Requirement |
| :--- | :--- |
| [Go](https://go.dev/dl/) | Version 1.24 or compatible newer version |
| [xk6](https://github.com/grafana/xk6) | Custom k6 build tool |
| [Git](https://git-scm.com/) | Recommended for repository management |

Verify the Go installation:

```bash
go version
```

Install xk6:

```bash
go install go.k6.io/xk6/cmd/xk6@latest
```

Verify the xk6 installation:

```bash
xk6 version
```

Ensure the Go binary directory is included in your system PATH.

### Install Dependencies

From the project root:

```bash
go mod tidy
```

### Build for Windows

```powershell
.\build.bat
```

Output:

```text
better-k6.exe
```

### Build for Linux

From Windows, cross-compile the Linux executable:

```powershell
.\build.bat linux
```

Output:

```text
better-k6-linux
```

Alternatively, build directly from a Linux environment:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  xk6 build v1.0.0 --with better-k6=. --output better-k6-linux
```

Grant execution permission:

```bash
chmod +x better-k6-linux
```

### Verify the Executable

Windows:

```powershell
.\better-k6.exe version
```

Linux:

```bash
./better-k6-linux version
```

### Execute a Test

Windows:

```powershell
.\better-k6.exe run script.js
```

Linux:

```bash
./better-k6-linux run script.js
```

> [!NOTE]
> Go and xk6 are required to build Better K6.
> They are not required on machines that only execute the compiled binary.

---

## ⚡ Quick Start

Better K6 provides three native modules.

```javascript
import parameters from "k6/x/parameters";
import correlation from "k6/x/correlation";
import variables from "k6/x/variables";
```

A basic performance testing script:

```javascript
import http from "k6/http";

import parameters from "k6/x/parameters";
import correlation from "k6/x/correlation";
import variables from "k6/x/variables";

parameters.loadParameter("users", "./data/users.csv");

export default function () {
  variables.setAll(parameters.getParameterData("users"));

  const entry = variables.apply({
    url: "https://example.com/login",
    body: {
      username: "<!var-USERNAME>",
      password: "<!var-PASSWORD>",
    },
  });

  const response = http.post(entry.url, JSON.stringify(entry.body), {
    headers: {
      "Content-Type": "application/json",
    },
  });

  variables.setAll(correlation.extractValues(response.body, {
    SESSION_ID: {
      left: '"sessionId":"',
      right: '"',
    },
  }));

  console.log(variables.get("SESSION_ID"));
}
```

Replace the example endpoint and response boundaries with the actual
application under test.

### Execution Flow

```mermaid
flowchart TD
    A[Initialize Script] --> B[Load Parameter Sources]
    B --> C[Native SharedArray]
    C --> D[Start VU Iteration]
    D --> E[Allocate Parameter Data]
    E --> F[Variables Manager]
    F --> G[Apply Variables]
    G --> H[Execute Transaction]
    H --> I[Extract Correlation Values]
    I --> J[Store Extracted Variables]
    J --> K{More Transactions?}
    K -->|Yes| G
    K -->|No| L[End Iteration]
    L --> D
```

---

## 📦 Parameters Module

The Parameters module provides centralized parameter loading,
shared storage, sequential allocation, and variable replacement.

### Import

```javascript
import parameters from "k6/x/parameters";
```

### API Reference

| Function | Description |
| :--- | :--- |
| `loadParameter(name, source, format?)` | Loads a parameter dataset. |
| `getParameterData(name)` | Allocates and returns the next parameter record. |
| `getIndex(name)` | Returns the next allocation index. |
| `getCount(name)` | Returns the total number of records. |
| `reset(name)` | Resets the allocation counter. |
| `applyVariables(variables, entry)` | Replaces variable placeholders recursively. |

---

### loadParameter()

Loads a parameter dataset using native k6 SharedArray storage.

```javascript
parameters.loadParameter(name, source, format);
```

| Argument | Type | Required | Description |
| :--- | :--- | :---: | :--- |
| `name` | String | Yes | Unique dataset identifier. |
| `source` | String or Array | Yes | File path or inline array. |
| `format` | String | No | Explicit file format override. |

Supported formats:

| Format | Extension | Returned Record |
| :--- | :--- | :--- |
| CSV | `.csv` | Object |
| JSON | `.json` | Array element |
| TSV | `.tsv` | Object |
| TXT | `.txt` | String |
| Inline Array | N/A | Array element |

> [!IMPORTANT]
> `loadParameter()` must be called during the k6 initialization context,
> outside the default function and other VU execution functions.

```javascript
// Correct
parameters.loadParameter("users", "./data/users.csv");

export default function () {
  const user = parameters.getParameterData("users");
}
```

```javascript
// Incorrect
export default function () {
  parameters.loadParameter("users", "./data/users.csv");
}
```

Each dataset must have a unique name within the script.

---

### CSV Parameters

Example `users.csv`:

```csv
USERNAME,PASSWORD,USER_ID
user001,password001,00001
user002,password002,00002
user003,password003,00003
```

Load the dataset:

```javascript
parameters.loadParameter("users", "./data/users.csv");
```

Consume a record:

```javascript
const user = parameters.getParameterData("users");

console.log(user.USERNAME);
console.log(user.PASSWORD);
console.log(user.USER_ID);
```

Example returned object:

```javascript
{
  USERNAME: "user001",
  PASSWORD: "password001",
  USER_ID: "00001",
}
```

CSV features:

- Header-based object mapping.
- Quoted values.
- Embedded commas inside quoted values.
- Escaped double quotes.
- Multiline quoted fields.
- UTF-8 byte order mark removal.
- Leading zero preservation.
- Empty field support.
- Duplicate and empty header validation.
- Consistent column count validation.

> [!NOTE]
> All CSV field values are returned as strings.

---

### JSON Parameters

Example `products.json`:

```json
[
  {
    "PRODUCT_ID": "00001",
    "PRICE": 100,
    "AVAILABLE": true
  },
  {
    "PRODUCT_ID": "00002",
    "PRICE": 200,
    "AVAILABLE": false
  }
]
```

Load the dataset:

```javascript
parameters.loadParameter("products", "./data/products.json");
```

Consume a record:

```javascript
const product = parameters.getParameterData("products");

console.log(product.PRODUCT_ID);
console.log(product.PRICE);
```

JSON supports:

- Strings.
- Numbers.
- Booleans.
- Null values.
- Nested objects.
- Nested arrays.
- Arrays of primitive values.

Example primitive dataset:

```json
["0011", "0012", "0013"]
```

> [!IMPORTANT]
> The root element of a JSON parameter file must be an array.

---

### TSV Parameters

TSV uses tab-separated values instead of comma-separated values.

Example `sheets.tsv`:

```text
LOC	SHEETSEQ
0011	750001
0012	750002
0013	750003
```

Load the dataset:

```javascript
parameters.loadParameter("sheets", "./data/sheets.tsv");
```

Consume a record:

```javascript
const sheet = parameters.getParameterData("sheets");

console.log(sheet.LOC);
console.log(sheet.SHEETSEQ);
```

Example returned object:

```javascript
{
  LOC: "0011",
  SHEETSEQ: "750001",
}
```

TSV values are returned as strings.

---

### TXT Parameters

TXT files provide one parameter value per line.

Example `locations.txt`:

```text
0011
0012
0013
0014
```

Load the dataset:

```javascript
parameters.loadParameter("locations", "./data/locations.txt");
```

Consume a record:

```javascript
const location = parameters.getParameterData("locations");

console.log(location);
```

Example returned value:

```text
0011
```

Empty lines are ignored. Leading and trailing spaces within
non-empty lines are preserved.

---

### Inline Parameters

Parameter data can also be declared directly inside the script.

```javascript
parameters.loadParameter("divisions", [
  { SDIV: "60" },
  { SDIV: "61" },
  { SDIV: "21" },
]);
```

Consume a record:

```javascript
const division = parameters.getParameterData("divisions");

console.log(division.SDIV);
```

Primitive arrays are also supported.

```javascript
parameters.loadParameter("locations", [
  "0011",
  "0012",
  "0013",
]);
```

```javascript
const location = parameters.getParameterData("locations");
```

---

### Custom File Extensions

The file format is automatically detected from its extension.

An explicit format can be provided for files with custom extensions.

```javascript
parameters.loadParameter("users", "./data/users.dat", "csv");

parameters.loadParameter("products", "./data/products.data", "json");
```

Supported explicit formats:

```text
csv
json
tsv
txt
```

Unsupported formats throw an error.

---

### Multiple Parameter Datasets

A single script can load multiple independent datasets.

```javascript
parameters.loadParameter("users", "./data/users.csv");
parameters.loadParameter("products", "./data/products.json");
parameters.loadParameter("locations", "./data/locations.txt");
```

```javascript
export default function () {
  const user = parameters.getParameterData("users");
  const product = parameters.getParameterData("products");
  const location = parameters.getParameterData("locations");

  const data = {
    ...user,
    ...product,
    LOC: location,
  };

  console.log(JSON.stringify(data));
}
```

Each dataset maintains its own allocation counter.

Consuming a record from one dataset does not affect another dataset.

---

### getParameterData()

Allocates and returns the next available record.

```javascript
const data = parameters.getParameterData("users");
```

Parameter allocation is synchronized across concurrent VUs.

```mermaid
flowchart TD
    A[VU 1] --> D[Shared Allocation Counter]
    B[VU 2] --> D
    C[VU 3] --> D
    D --> E[Native SharedArray]
    E --> F[Record 0]
    E --> G[Record 1]
    E --> H[Record 2]
```

Example allocation sequence:

| Request | VU | Iteration | Allocated Index |
| :---: | :---: | :---: | :---: |
| 1 | 1 | 0 | 0 |
| 2 | 2 | 0 | 1 |
| 3 | 3 | 0 | 2 |
| 4 | 2 | 1 | 3 |
| 5 | 1 | 1 | 4 |

Allocation is based on request order, not VU ID or iteration number.

### Recommended Usage

Allocate parameter data once at the beginning of each iteration.

```javascript
export default function () {
  const user = parameters.getParameterData("users");

  transactionOne(user);
  transactionTwo(user);
  transactionThree(user);
}
```

All transactions within that iteration can reuse the same record.

> [!WARNING]
> Every call to `getParameterData()` consumes another record.
> When all records are consumed, the module throws an error.
> Automatic cycling and random allocation are not currently supported.

---

### getIndex()

Returns the next available allocation index.

```javascript
const index = parameters.getIndex("users");

console.log(index);
```

Example:

```javascript
parameters.getParameterData("users");
parameters.getParameterData("users");

console.log(parameters.getIndex("users")); // 2
```

The index starts at zero.

Calling `getIndex()` does not consume a parameter record.

---

### getCount()

Returns the total number of records in a dataset.

```javascript
const count = parameters.getCount("users");

console.log(`Total records: ${count}`);
```

The remaining number of records can be estimated using:

```javascript
const remaining = parameters.getCount("users") - parameters.getIndex("users");

console.log(`Remaining records: ${remaining}`);
```

> [!NOTE]
> Other VUs may consume records immediately after the remaining
> count is calculated.

---

### reset()

Resets the allocation counter of a dataset.

```javascript
parameters.reset("users");
```

The next allocation starts again from index zero.

Resetting a dataset does not remove or reload its SharedArray data.

> [!CAUTION]
> Do not reset a dataset while other VUs are consuming its records.
> Previously allocated indices may be reused.

---

### applyVariables()

Automatically replaces variable placeholders throughout an entry.

```javascript
parameters.applyVariables(variables, entry);
```

#### Placeholder Format

```text
<!var-VARIABLE_NAME>
```

#### Basic Example

```javascript
const variables = {
  LOC: "0011",
  SHEETSEQ: "750001",
};

const entry = {
  url: "https://example.com/<!var-LOC>",
  body: {
    location: "<!var-LOC>",
    sheet: "<!var-SHEETSEQ>",
  },
};

const result = parameters.applyVariables(variables, entry);
```

Result:

```javascript
{
  url: "https://example.com/0011",
  body: {
    location: "0011",
    sheet: "750001",
  },
}
```

#### Multiple Placeholders

```javascript
const result = parameters.applyVariables({
  LOC: "0011",
  SHEETSEQ: "750001",
}, {
  body: "Location=<!var-LOC>&Sheet=<!var-SHEETSEQ>",
});
```

Result:

```javascript
{
  body: "Location=0011&Sheet=750001",
}
```

#### Nested Objects and Arrays

```javascript
const result = parameters.applyVariables({
  USER_ID: "00001",
  LOC: "0011",
}, {
  headers: {
    location: "<!var-LOC>",
  },
  body: {
    users: [
      {
        id: "<!var-USER_ID>",
      },
    ],
  },
});
```

#### SOAP and XML

```javascript
const variables = {
  LOC: "0011",
  SHEETSEQ: "750001",
};

const entry = {
  body: `
    <Request>
      <Location><!var-LOC></Location>
      <SheetSequence><!var-SHEETSEQ></SheetSequence>
    </Request>
  `,
};

const result = parameters.applyVariables(variables, entry);
```

#### Replacement Rules

| Condition | Behavior |
| :--- | :--- |
| Variable exists | Replaces the placeholder. |
| Variable does not exist | Preserves the original placeholder. |
| Variable is a string | Inserts the string. |
| Variable is a number | Converts the number to a string. |
| Variable is a boolean | Inserts `true` or `false`. |
| Variable is null | Inserts `null`. |
| Variable is an object | Inserts serialized JSON. |
| Variable is an array | Inserts serialized JSON. |
| Entry contains nested objects | Recursively processes their values. |
| Entry contains arrays | Recursively processes their elements. |
| Entry contains non-string values | Preserves those values. |

Object property names are not modified.

The original entry is preserved. The function returns a new
processed entry.

> [!IMPORTANT]
> Replacement is textual. It does not automatically perform JSON,
> XML, HTML, or URL escaping. Escape parameter values when required
> by the destination format.

---

## 🎯 Correlation Module

The Correlation module extracts dynamic values from application
responses for reuse in subsequent transactions.

It supports boundary extraction, structured object extraction,
and regular expression extraction.

### Import

```javascript
import correlation from "k6/x/correlation";
```

### API Reference

| Function | Description |
| :--- | :--- |
| `extractValues(text, mappings)` | Extracts multiple values using boundaries. |
| `extractBetween(text, left, right)` | Extracts a single value using boundaries. |
| `extractValue(data, path)` | Extracts a value from a structured object. |
| `extractRegex(text, pattern, group?)` | Extracts a regular expression match. |

---

### extractValues()

Extracts multiple dynamic values from a response using left
and right boundaries.

```javascript
correlation.extractValues(text, mappings);
```

Mapping configuration:

| Property | Type | Required | Description |
| :--- | :--- | :---: | :--- |
| `left` | String | Yes | Starting boundary. |
| `right` | String | Yes | Ending boundary. |
| `occurrence` | Integer | No | Match occurrence, starting at 1. |

The default occurrence is `1`.

### Boundary Extraction Concept

```text
Response:
<sessionId>ABC123</sessionId>

Left Boundary:  <sessionId>
Right Boundary: </sessionId>

Extracted Value: ABC123
```

#### JSON Response

```javascript
const response = '{"sessionId":"ABC123","userId":"00001"}';

const extracted = correlation.extractValues(response, {
  SESSION_ID: {
    left: '"sessionId":"',
    right: '"',
  },
  USER_ID: {
    left: '"userId":"',
    right: '"',
  },
});
```

Result:

```javascript
{
  SESSION_ID: "ABC123",
  USER_ID: "00001",
}
```

#### XML and SOAP Response

```javascript
const response = `
  <Response>
    <SessionId>ABC123</SessionId>
    <Location>0011</Location>
    <SheetSequence>750001</SheetSequence>
  </Response>
`;

const extracted = correlation.extractValues(response, {
  SESSION_ID: {
    left: "<SessionId>",
    right: "</SessionId>",
  },
  LOC: {
    left: "<Location>",
    right: "</Location>",
  },
  SHEETSEQ: {
    left: "<SheetSequence>",
    right: "</SheetSequence>",
  },
});
```

Result:

```javascript
{
  SESSION_ID: "ABC123",
  LOC: "0011",
  SHEETSEQ: "750001",
}
```

#### HTML Response

```javascript
const response = `
  <input type="hidden" name="csrf_token" value="ABC123">
`;

const extracted = correlation.extractValues(response, {
  CSRF_TOKEN: {
    left: 'name="csrf_token" value="',
    right: '"',
  },
});
```

Result:

```javascript
{
  CSRF_TOKEN: "ABC123",
}
```

#### Multiple Occurrences

```javascript
const response = `
  <product>00001</product>
  <product>00002</product>
  <product>00003</product>
`;

const extracted = correlation.extractValues(response, {
  FIRST_PRODUCT: {
    left: "<product>",
    right: "</product>",
    occurrence: 1,
  },
  SECOND_PRODUCT: {
    left: "<product>",
    right: "</product>",
    occurrence: 2,
  },
  THIRD_PRODUCT: {
    left: "<product>",
    right: "</product>",
    occurrence: 3,
  },
});
```

Result:

```javascript
{
  FIRST_PRODUCT: "00001",
  SECOND_PRODUCT: "00002",
  THIRD_PRODUCT: "00003",
}
```

#### Boundary Extraction Rules

- Boundaries are literal strings, not regular expressions.
- Boundaries are case-sensitive.
- Left and right boundaries are excluded from the result.
- Matching begins from the start of the response.
- Occurrences are counted from 1.
- Matches are processed sequentially without overlapping.
- Extracted values are always strings.
- Leading zeros are preserved.
- Empty extracted values are supported.
- Empty or missing boundaries are invalid.
- Missing occurrences throw an error.

> [!NOTE]
> Boundary extraction operates on raw response text.
> The response does not need to be valid JSON, XML, or HTML.
> Boundaries must match the actual response formatting, including spaces.

---

### extractBetween()

Extracts a single value using left and right boundaries.

```javascript
correlation.extractBetween(text, left, right);
```

Example:

```javascript
const response = "<session>ABC123</session>";

const session = correlation.extractBetween(
  response,
  "<session>",
  "</session>",
);

console.log(session);
```

Result:

```text
ABC123
```

This function returns the first matching occurrence.

Use `extractValues()` when a specific occurrence is required.

Missing or invalid boundaries throw an error.

---

### extractValue()

Extracts a value from a structured JavaScript object using
a property path.

```javascript
correlation.extractValue(data, path);
```

Example:

```javascript
const response = {
  data: {
    user: {
      id: "00001",
      name: "John",
    },
  },
};

const userId = correlation.extractValue(response, "data.user.id");

console.log(userId);
```

Result:

```text
00001
```

#### Array Index Extraction

```javascript
const response = {
  products: [
    { id: "00001" },
    { id: "00002" },
  ],
};

const productId = correlation.extractValue(response, "products.1.id");

console.log(productId);
```

Result:

```text
00002
```

#### Array-Based Paths

Property paths can also be provided as arrays.

```javascript
const productId = correlation.extractValue(response, [
  "products",
  1,
  "id",
]);
```

Array-based paths are useful when property names contain dots.

```javascript
const data = {
  "user.id": "00001",
};

const userId = correlation.extractValue(data, ["user.id"]);
```

> [!NOTE]
> Unlike boundary extraction, `extractValue()` preserves the original
> value type and returns `undefined` when a property is not found.

For HTTP JSON responses:

```javascript
const value = correlation.extractValue(response.json(), "data.id");
```

---

### extractRegex()

Extracts a value using a JavaScript-compatible regular expression.

```javascript
correlation.extractRegex(text, pattern, group);
```

| Argument | Type | Required | Description |
| :--- | :--- | :---: | :--- |
| `text` | String | Yes | Source text. |
| `pattern` | String or RegExp | Yes | Regular expression pattern. |
| `group` | Integer | No | Capture group index. |

The default capture group is `1`.

#### Basic Example

```javascript
const response = "Session ID: ABC123";

const session = correlation.extractRegex(
  response,
  "Session ID: ([A-Z0-9]+)",
);

console.log(session);
```

Result:

```text
ABC123
```

#### Multiple Capture Groups

```javascript
const response = "LOC=0011;SHEETSEQ=750001";

const location = correlation.extractRegex(
  response,
  "LOC=(\\d+);SHEETSEQ=(\\d+)",
  1,
);

const sheet = correlation.extractRegex(
  response,
  "LOC=(\\d+);SHEETSEQ=(\\d+)",
  2,
);
```

Results:

```text
location = 0011
sheet    = 750001
```

#### Complete Match

Use group `0` to return the entire matched expression.

```javascript
const result = correlation.extractRegex(
  "Order: ORD-12345",
  "ORD-\\d+",
  0,
);
```

Result:

```text
ORD-12345
```

Missing matches or unavailable capture groups throw an error.

---

## 🗃 Variables Module

The Variables module manages parameter values, correlated values,
temporary data, and persistent data throughout test execution.

### Import

```javascript
import variables from "k6/x/variables";
```

### API Reference

| Function | Description |
| :--- | :--- |
| `set(name, value, scope?)` | Stores a variable. |
| `setAll(values, scope?)` | Stores multiple variables. |
| `get(name, scope?)` | Retrieves a variable. |
| `getAll(scope?)` | Retrieves a variables object. |
| `has(name, scope?)` | Checks whether a variable exists. |
| `remove(name, scope?)` | Removes a variable. |
| `clear(scope?)` | Clears variables from a scope. |
| `apply(entry)` | Applies available variables to an entry. |
| `beginIteration()` | Manually clears iteration variables. |

> [!IMPORTANT]
> Variables Manager functions must be called during VU execution,
> not during script initialization.

---

### Variable Scopes

Better K6 supports three variable scopes.

| Scope | Shared Across VUs | Persists Across Iterations |
| :--- | :---: | :---: |
| `iteration` | ❌ | ❌ |
| `vu` | ❌ | ✅ |
| `shared` | ✅ | ✅ |

```mermaid
flowchart TD
    S[Shared Variables]
    S --> V1[VU 1 Variables]
    S --> V2[VU 2 Variables]
    V1 --> I1[Iteration 1 Variables]
    V1 --> I2[Iteration 2 Variables]
    V2 --> I3[Iteration 1 Variables]
    V2 --> I4[Iteration 2 Variables]
```

---

### Iteration Scope

The default variable scope.

Iteration variables are available only during the current iteration
of the current VU.

```javascript
variables.set("LOC", "0011");
```

Equivalent to:

```javascript
variables.set("LOC", "0011", "iteration");
```

Iteration variables are automatically cleared when the manager
detects a new VU iteration.

Recommended for:

- CSV parameter records.
- Transaction-specific values.
- Temporary correlation values.
- Generated request data.

---

### VU Scope

VU variables remain available across iterations of the same VU.

```javascript
variables.set("SESSION_ID", "ABC123", "vu");
```

Example:

```javascript
export default function () {
  const previous = variables.get("PREVIOUS_ID", "vu");

  console.log(`Previous ID: ${previous}`);

  variables.set("PREVIOUS_ID", `ID-${__ITER}`, "vu");
}
```

Example execution:

| Iteration | Previous Value | Stored Value |
| :---: | :--- | :--- |
| 0 | `undefined` | `ID-0` |
| 1 | `ID-0` | `ID-1` |
| 2 | `ID-1` | `ID-2` |
| 3 | `ID-2` | `ID-3` |

Each VU maintains its own persistent variables independently.

Recommended for:

- Session tokens.
- Previously created records.
- User-specific identifiers.
- Data required by subsequent iterations.
- VU-specific workflow state.

---

### Shared Scope

Shared variables are accessible by all VUs within the same
Better K6 process.

```javascript
variables.set("GLOBAL_TOKEN", "ABC123", "shared");
```

Retrieve the shared value:

```javascript
const token = variables.get("GLOBAL_TOKEN", "shared");
```

Shared storage is protected by a mutex to synchronize concurrent
access.

Recommended for:

- Shared application identifiers.
- Common runtime configuration.
- Values intentionally exchanged between VUs.
- Process-wide test state.

> [!WARNING]
> Shared variables use last-write-wins behavior.
> Multiple VUs writing to the same variable may overwrite each
> other's values.

Shared variables are not automatically shared between separate
Better K6 processes or distributed load generators.

---

### Variable Priority

When the same variable exists in multiple scopes, the following
priority is used:

| Priority | Scope |
| :---: | :--- |
| 1 | `iteration` |
| 2 | `vu` |
| 3 | `shared` |

Example:

```javascript
variables.set("LOC", "0011", "shared");
variables.set("LOC", "0012", "vu");
variables.set("LOC", "0013", "iteration");

console.log(variables.get("LOC"));
```

Result:

```text
0013
```

A specific scope can be requested explicitly.

```javascript
variables.get("LOC", "shared");    // "0011"
variables.get("LOC", "vu");        // "0012"
variables.get("LOC", "iteration"); // "0013"
```

---

### set()

Stores a single variable.

```javascript
variables.set(name, value, scope);
```

Examples:

```javascript
variables.set("USERNAME", "user001");
variables.set("SESSION_ID", "ABC123", "vu");
variables.set("GLOBAL_ID", "00001", "shared");
```

Supported values include:

- Strings.
- Numbers.
- Booleans.
- Null values.
- JSON-serializable objects.
- JSON-serializable arrays.

```javascript
variables.set("USER", {
  id: "00001",
  name: "John",
}, "vu");
```

Variables are serialized when stored.

Unsupported or non-serializable values may throw an error.

---

### setAll()

Stores multiple variables from an object.

```javascript
variables.setAll(values, scope);
```

Example:

```javascript
variables.setAll({
  LOC: "0011",
  SHEETSEQ: "750001",
  USER_ID: "00001",
});
```

Load a parameter record directly into the Variables Manager:

```javascript
variables.setAll(parameters.getParameterData("users"));
```

Store correlated values:

```javascript
variables.setAll(correlation.extractValues(response.body, {
  SESSION_ID: {
    left: "<SessionId>",
    right: "</SessionId>",
  },
}));
```

Persist multiple variables across iterations:

```javascript
variables.setAll({
  SESSION_ID: "ABC123",
  USER_ID: "00001",
}, "vu");
```

Existing variables with the same name in the selected scope
are overwritten.

> [!NOTE]
> `setAll()` expects an object. Wrap primitive parameter records
> in an object before storing them.

```javascript
variables.set("LOC", parameters.getParameterData("locations"));
```

---

### get()

Retrieves a variable.

```javascript
variables.get(name, scope);
```

Example:

```javascript
const location = variables.get("LOC");
```

Retrieve from a specific scope:

```javascript
const session = variables.get("SESSION_ID", "vu");
```

When no scope is specified, the variable priority rules are used.

Missing variables return `undefined`.

---

### getAll()

Returns an object containing stored variables.

```javascript
const data = variables.getAll();

console.log(JSON.stringify(data));
```

Without a scope, variables from all scopes are merged using
the variable priority rules.

Retrieve only a specific scope:

```javascript
const iterationData = variables.getAll("iteration");
const vuData = variables.getAll("vu");
const sharedData = variables.getAll("shared");
```

Returned values are snapshots of stored data.

Use `set()` or `setAll()` to persist modifications.

---

### has()

Checks whether a variable exists.

```javascript
variables.has(name, scope);
```

Example:

```javascript
if (variables.has("SESSION_ID", "vu")) {
  console.log("Existing session is available.");
}
```

Returns:

```text
true or false
```

Without a scope, all scopes are searched according to
variable priority.

A stored value of `null`, `false`, `0`, or an empty string
still counts as an existing variable.

---

### remove()

Removes a variable from the selected scope.

```javascript
variables.remove(name, scope);
```

Examples:

```javascript
variables.remove("TEMP_ID");

variables.remove("SESSION_ID", "vu");

variables.remove("GLOBAL_TOKEN", "shared");
```

The default scope is `iteration`.

Removing a variable from one scope does not remove variables
with the same name from other scopes.

---

### clear()

Removes all variables from the selected scope.

```javascript
variables.clear(scope);
```

Examples:

```javascript
variables.clear("iteration");

variables.clear("vu");

variables.clear("shared");
```

Calling without a scope clears iteration variables.

```javascript
variables.clear();
```

> [!CAUTION]
> Clearing shared variables affects all VUs within the process.

---

### beginIteration()

Manually clears the current iteration's variables.

```javascript
variables.beginIteration();
```

Example:

```javascript
export default function () {
  variables.beginIteration();

  variables.setAll(parameters.getParameterData("users"));

  // Execute transactions.
}
```

VU and shared variables are preserved.

Calling this function is optional because iteration changes
are automatically detected by the Variables Manager.

---

### apply()

Automatically applies available variables to an entry.

```javascript
variables.apply(entry);
```

Example:

```javascript
variables.setAll({
  LOC: "0011",
  SHEETSEQ: "750001",
});

const entry = variables.apply({
  url: "https://example.com/<!var-LOC>",
  body: {
    sheet: "<!var-SHEETSEQ>",
  },
});
```

Result:

```javascript
{
  url: "https://example.com/0011",
  body: {
    sheet: "750001",
  },
}
```

This function uses the same recursive replacement logic as
`parameters.applyVariables()`.

The difference is that variables are automatically collected
from the Variables Manager.

| Function | Variable Source |
| :--- | :--- |
| `parameters.applyVariables(data, entry)` | Explicit variables object. |
| `variables.apply(entry)` | Variables Manager storage. |

The original entry is preserved in both cases.

---

## 🔗 Complete Example

The following example demonstrates parameter allocation,
boundary correlation, variable replacement, and persistent
VU variables working together.

### Parameter File

`data/products.csv`

```csv
PRODUCT_ID,LOC
00001,0011
00002,0012
00003,0013
00004,0014
```

### Test Script

```javascript
import http from "k6/http";
import { check } from "k6";

import parameters from "k6/x/parameters";
import correlation from "k6/x/correlation";
import variables from "k6/x/variables";

export const options = {
  scenarios: {
    products: {
      executor: "per-vu-iterations",
      vus: 2,
      iterations: 2,
    },
  },
};

parameters.loadParameter("products", "./data/products.csv");

const BASE_URL = "https://example.com";

export default function () {
  // ============================================================
  // PARAMETERS
  // ============================================================

  variables.setAll(parameters.getParameterData("products"));

  // ============================================================
  // PREVIOUS ITERATION DATA
  // ============================================================

  if (variables.has("PREVIOUS_ORDER_ID", "vu")) {
    console.log(`Previous order: ${variables.get("PREVIOUS_ORDER_ID", "vu")}`);
  }

  // ============================================================
  // TRANSACTION 1 - CREATE ORDER
  // ============================================================

  const createEntry = variables.apply({
    url: `${BASE_URL}/orders`,
    headers: {
      "Content-Type": "application/json",
    },
    body: {
      productId: "<!var-PRODUCT_ID>",
      location: "<!var-LOC>",
    },
  });

  const createResponse = http.post(
    createEntry.url,
    JSON.stringify(createEntry.body),
    {
      headers: createEntry.headers,
    },
  );

  const created = check(createResponse, {
    "Create order successful": (response) => response.status === 201,
  });

  if (!created) return;

  // ============================================================
  // CORRELATION
  // ============================================================

  const extracted = correlation.extractValues(createResponse.body, {
    ORDER_ID: {
      left: '"orderId":"',
      right: '"',
    },
  });

  variables.setAll(extracted);

  // ============================================================
  // TRANSACTION 2 - GET ORDER
  // ============================================================

  const getEntry = variables.apply({
    url: `${BASE_URL}/orders/<!var-ORDER_ID>`,
  });

  const getResponse = http.get(getEntry.url);

  check(getResponse, {
    "Get order successful": (response) => response.status === 200,
  });

  // ============================================================
  // PERSIST DATA FOR THE NEXT ITERATION
  // ============================================================

  variables.set("PREVIOUS_ORDER_ID", variables.get("ORDER_ID"), "vu");
}
```

Replace the example URL with your application endpoint.

The response boundaries must match the actual application response.

### Module Interaction

```mermaid
flowchart LR
    A[Parameter Sources] --> B[Parameters Module]
    B --> C[Variables Manager]
    C --> D[Apply Variables]
    D --> E[HTTP Request]
    E --> F[HTTP Response]
    F --> G[Correlation Module]
    G --> C
    C --> H[Next Iteration]
```

### Data Lifecycle

| Stage | Operation |
| :--- | :--- |
| Initialization | Load parameter datasets. |
| Iteration Start | Allocate new parameter records. |
| Variable Storage | Store parameter values in iteration scope. |
| Before Request | Apply available variables to the entry. |
| After Response | Extract dynamic correlation values. |
| Subsequent Request | Reuse parameter and correlation values. |
| Iteration End | Persist selected values in VU scope. |
| Next Iteration | Clear temporary variables and retain persistent values. |

---

## 🧪 Testing

Better K6 includes test scripts for validating the native modules.

### Parameter Test

```powershell
.\better-k6.exe run tests/parameters.js
```

Validates:

- Shared parameter allocation.
- Multiple parameter datasets.
- Concurrent VU access.
- Parameter record consumption.

### Parameter Formats Test

```powershell
.\better-k6.exe run tests/formats.js
```

Validates:

- JSON parameter loading.
- TSV parameter loading.
- TXT parameter loading.
- Inline parameter loading.
- Leading zero preservation.

### Correlation Test

```powershell
.\better-k6.exe run tests/correlation.js
```

Validates:

- Boundary extraction.
- Multiple occurrences.
- Structured property extraction.
- Regular expression extraction.

### Variables Test

```powershell
.\better-k6.exe run tests/variables.js
```

Validates:

- Automatic iteration variable clearing.
- VU variable persistence.
- Shared variable persistence.
- Variable scope priority.
- Correlation integration.
- Variable replacement.
- Variable removal.

For Linux, replace `.\better-k6.exe` with `./better-k6-linux`.

---

## ⚠ Limitations

### Parameter Allocation

- Allocation is sequential.
- Dataset exhaustion throws an error.
- Automatic cycling is not currently supported.
- Random allocation is not currently supported.
- Parameter uniqueness applies to allocated indices, not record values.
- Duplicate values inside the source file remain possible.
- Dataset names must be unique.
- Counters are shared only within the same Better K6 process.
- Parameter records are consumed per function call, not automatically
  per iteration.

### Parameter Formats

The currently supported file formats are:

- CSV
- JSON
- TSV
- TXT

Inline JavaScript arrays are also supported.

Other formats such as Excel, YAML, and XML parameter files
are not currently implemented.

### Correlation

- Boundary extraction is case-sensitive.
- Boundary extraction depends on exact response formatting.
- Missing boundaries throw an error.
- Boundary extraction does not automatically decode escaped values.
- Structured extraction returns `undefined` for missing properties.

### Variables

- VU variables are isolated to their respective VUs.
- Shared variables are process-wide, not distributed.
- Variables are not persisted after the process terminates.
- Shared variables use last-write-wins behavior.
- Individual storage operations are synchronized.
- Multiple separate operations do not form an atomic transaction.
- Stored values must be JSON-serializable.

For example, the following operation is not atomic:

```javascript
const count = variables.get("COUNT", "shared") || 0;

variables.set("COUNT", count + 1, "shared");
```

Another VU may modify the value between the `get()` and `set()`
operations.

### Variable Replacement

- Replacement is performed on string values.
- Missing variables preserve their placeholders.
- Object property names are not replaced.
- Replacement does not automatically escape values.
- Inserted values are not recursively expanded as new placeholders.

---

## 📋 Development Status

| Feature | Implementation Status |
| :--- | :--- |
| Native Parameters Module | ✅ Implemented |
| Native Correlation Module | ✅ Implemented |
| Native Variables Module | ✅ Implemented |
| Native SharedArray Integration | 🧪 Pending Runtime Verification |
| CSV Parameters | ✅ Implemented |
| JSON Parameters | ✅ Implemented |
| TSV Parameters | ✅ Implemented |
| TXT Parameters | ✅ Implemented |
| Inline Parameters | ✅ Implemented |
| Sequential Parameter Allocation | ✅ Implemented |
| Recursive Variable Replacement | ✅ Implemented |
| Boundary Correlation | ✅ Implemented |
| Regex Correlation | ✅ Implemented |
| Structured Object Correlation | ✅ Implemented |
| Iteration Variables | ✅ Implemented |
| Persistent VU Variables | ✅ Implemented |
| Shared Variables | ✅ Implemented |
| Windows Build Configuration | ✅ Implemented |
| Linux Build Configuration | ✅ Implemented |
| Executable Compilation | 🧪 Pending Verification |
| Runtime Test Execution | 🧪 Pending Verification |

> [!NOTE]
> Implemented indicates that the corresponding source code exists.
> Successful compilation and runtime testing are required before
> considering the implementation production-ready.

---

<div align="center">

## ⚡ Better K6

**Simplifying Performance Testing.**

Built with Go and powered by Grafana k6.

[Grafana k6](https://grafana.com/docs/k6/) ·
[xk6](https://github.com/grafana/xk6) ·
[Go](https://go.dev/)

</div>
