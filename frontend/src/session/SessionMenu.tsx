import Button from "../components/ui/button/Button";
import { useNavigate } from "react-router-dom";
import useSession from "./useSession";

export default function SessionMenu() {
  const { principal } = useSession();
  const navigate = useNavigate();

  const signOut = () => {
    navigate("/auth/signed-out", { replace: true });
  };

  return (
    <div className="flex items-center gap-3">
      <span className="hidden text-sm text-gray-600 dark:text-gray-300 sm:inline">
        {principal?.displayName}
      </span>
      <Button size="sm" variant="outline" onClick={signOut}>
        Sign out
      </Button>
    </div>
  );
}
