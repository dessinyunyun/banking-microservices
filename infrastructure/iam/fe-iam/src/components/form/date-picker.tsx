import { useEffect, useRef } from "react";
import flatpickr from "flatpickr";
import "flatpickr/dist/flatpickr.css";
import type { Instance } from "flatpickr/dist/types/instance";
import type { DateOption, Hook } from "flatpickr/dist/types/options";

import { CalenderIcon } from "../../icons";
import Label from "./Label";

type PropsType = {
  id: string;
  name?: string;
  mode?: "single" | "multiple" | "range" | "time";
  onChange?: Hook | Hook[];
  onValueChange?: (value: string) => void;
  defaultDate?: DateOption;
  value?: string;
  minDate?: DateOption;
  maxDate?: DateOption;
  disabled?: boolean;
  label?: string;
  placeholder?: string;
};

export default function DatePicker({
  id,
  name,
  mode = "single",
  onChange,
  onValueChange,
  label,
  defaultDate,
  value,
  minDate,
  maxDate,
  disabled = false,
  placeholder,
}: PropsType) {
  const inputRef = useRef<HTMLInputElement>(null);
  const instanceRef = useRef<Instance | null>(null);
  const onChangeRef = useRef(onChange);
  const onValueChangeRef = useRef(onValueChange);
  const initialDateRef = useRef<DateOption | undefined>(value || defaultDate);

  useEffect(() => {
    onChangeRef.current = onChange;
  }, [onChange]);

  useEffect(() => {
    onValueChangeRef.current = onValueChange;
  }, [onValueChange]);

  useEffect(() => {
    if (!inputRef.current) return;

    const proxyOnChange: Hook = (dates, currentDateString, instance, data) => {
      onValueChangeRef.current?.(currentDateString);

      const externalOnChange = onChangeRef.current;
      if (Array.isArray(externalOnChange)) {
        externalOnChange.forEach((hook) =>
          hook(dates, currentDateString, instance, data),
        );
      } else {
        externalOnChange?.(dates, currentDateString, instance, data);
      }
    };

    const instance = flatpickr(inputRef.current, {
      mode,
      static: true,
      monthSelectorType: "static",
      dateFormat: "Y-m-d",
      defaultDate: initialDateRef.current,
      onChange: proxyOnChange,
    });

    instanceRef.current = instance;

    return () => {
      instance.destroy();
      instanceRef.current = null;
    };
  }, [mode]);

  useEffect(() => {
    instanceRef.current?.set("minDate", minDate);
  }, [minDate]);

  useEffect(() => {
    instanceRef.current?.set("maxDate", maxDate);
  }, [maxDate]);

  useEffect(() => {
    const instance = instanceRef.current;
    if (!instance || value === undefined) return;

    if (!value) {
      instance.clear(false);
      return;
    }

    if (instance.input.value !== value) {
      instance.setDate(value, false);
    }
  }, [value]);

  return (
    <div>
      {label && <Label htmlFor={id}>{label}</Label>}

      <div className="relative">
        <input
          ref={inputRef}
          id={id}
          name={name}
          disabled={disabled}
          placeholder={placeholder}
          className="h-11 w-full appearance-none rounded-lg border border-gray-300 bg-transparent px-4 py-2.5 pr-11 text-sm text-gray-800 shadow-theme-xs placeholder:text-gray-400 focus:border-brand-300 focus:outline-hidden focus:ring-3 focus:ring-brand-500/20 disabled:cursor-not-allowed disabled:bg-gray-100 disabled:opacity-40 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90 dark:placeholder:text-white/30 dark:focus:border-brand-800 dark:disabled:bg-gray-800"
        />

        <span
          className={`pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-gray-500 dark:text-gray-400 ${
            disabled ? "opacity-40" : ""
          }`}
        >
          <CalenderIcon className="size-5" />
        </span>
      </div>
    </div>
  );
}
