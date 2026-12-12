import { useState, type FormEvent } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { toast } from "sonner";

import { getErrorMessage } from "../../api/error";
import { loginForAuthorization } from "../../auth/service";
import { EyeCloseIcon, EyeIcon } from "../../icons";
import useSession from "../../session/useSession";
import { AppToast } from "../common/AppToast";
import Label from "../form/Label";
import Input from "../form/input/InputField";
import Button from "../ui/button/Button";

export default function SignInForm() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { signIn } = useSession();
  const [showPassword, setShowPassword] = useState(false);
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const authorizationTransaction = searchParams.get(
    "authorization_transaction",
  );

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setSubmitting(true);

    try {
      if (authorizationTransaction) {
        const result = await loginForAuthorization({
          identifier,
          password,
          authorization_transaction: authorizationTransaction,
        });
        window.location.assign(result.redirect_url);
        return;
      }
      await signIn({ identifier, password });
      toast.custom(() => (
        <AppToast title="Success" message="Login berhasil." variant="success" />
      ));
      navigate("/");
    } catch (error) {
      toast.custom(() => (
        <AppToast
          title="Login Failed"
          message={getErrorMessage(error)}
          variant="error"
        />
      ));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="flex w-full flex-1 flex-col justify-center">
      <div className="w-full max-w-md mx-auto">
        <div className="mb-5 sm:mb-8">
          <h1 className="mb-2 font-semibold text-gray-800 text-title-sm dark:text-white/90 sm:text-title-md">
            Sign in
          </h1>
          <p className="text-sm text-gray-500 dark:text-gray-400">
            {authorizationTransaction
              ? "Sign in to continue securely to the requesting application."
              : "Enter your IAM username or email and password."}
          </p>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="space-y-6">
            <div>
              <Label>
                Email/username <span className="text-error-500">*</span>
              </Label>
              <Input
                placeholder="Enter your email or username"
                value={identifier}
                onChange={(event) => setIdentifier(event.target.value)}
              />
            </div>

            <div>
              <Label>
                Password <span className="text-error-500">*</span>
              </Label>
              <div className="relative">
                <Input
                  type={showPassword ? "text" : "password"}
                  placeholder="Enter your password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((visible) => !visible)}
                  className="absolute z-30 -translate-y-1/2 right-4 top-1/2"
                  aria-label={showPassword ? "Hide password" : "Show password"}
                >
                  {showPassword ? (
                    <EyeIcon className="fill-gray-500 dark:fill-gray-400 size-5" />
                  ) : (
                    <EyeCloseIcon className="fill-gray-500 dark:fill-gray-400 size-5" />
                  )}
                </button>
              </div>
            </div>

            <Button
              type="submit"
              className="w-full"
              size="sm"
              disabled={submitting}
            >
              {submitting ? "Signing in..." : "Sign in"}
            </Button>
          </div>
        </form>
      </div>
    </div>
  );
}
