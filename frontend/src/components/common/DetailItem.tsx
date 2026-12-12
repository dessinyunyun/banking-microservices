interface DetailItemProps {
  label: string;
  value: string | number | null | undefined;
}

export default function DetailItem({ label, value }: DetailItemProps) {
  return (
    <div>
      <p className="mb-2 text-xs text-gray-500 dark:text-gray-400">{label}</p>
      <p className="break-words text-sm font-medium text-gray-800 dark:text-white/90">
        {value === null || value === undefined || value === "" ? "-" : value}
      </p>
    </div>
  );
}
