import { useContext } from "react";
import { Link } from "react-router";

import { AngleLeftIcon } from "../../icons";
import { ShellContext } from "../../layout/shell-context";
import Button from "../ui/button/Button";

interface BreadcrumbProps {
  pageTitle: string;
  backLabel?: string;
  onBack?: () => void;
}

const PageBreadcrumb: React.FC<BreadcrumbProps> = ({
  pageTitle,
  backLabel = "Back",
  onBack,
}) => {
  const shell = useContext(ShellContext);

  return (
    <div className="flex flex-wrap items-center justify-between gap-3 mb-6">
      <div className="flex flex-wrap items-center gap-3">
        {onBack && (
          <Button
            size="sm"
            variant="outline"
            startIcon={<AngleLeftIcon className="size-4" />}
            onClick={onBack}
          >
            {backLabel}
          </Button>
        )}

        <nav aria-label="Breadcrumb">
          <ol className="flex items-center gap-1.5">
            {shell && (
              <li>
                <Link
                  className="inline-flex items-center gap-1.5 text-sm text-gray-500 dark:text-gray-400"
                  to={shell.breadcrumbRoot.path}
                >
                  {shell.breadcrumbRoot.label}
                  <svg
                    className="stroke-current"
                    width="17"
                    height="16"
                    viewBox="0 0 17 16"
                    fill="none"
                    xmlns="http://www.w3.org/2000/svg"
                  >
                    <path
                      d="M6.0765 12.667L10.2432 8.50033L6.0765 4.33366"
                      stroke="currentColor"
                      strokeWidth="1.2"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                  </svg>
                </Link>
              </li>
            )}
            <li
              className="text-sm text-gray-800 dark:text-white/90"
              aria-current="page"
            >
              {pageTitle}
            </li>
          </ol>
        </nav>
      </div>
    </div>
  );
};

export default PageBreadcrumb;
