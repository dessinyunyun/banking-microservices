import { useOutletContext } from "react-router";

import type { Application } from "../types";

interface ApplicationContextValue {
  application: Application;
}

export default function useApplicationContext() {
  return useOutletContext<ApplicationContextValue>();
}

