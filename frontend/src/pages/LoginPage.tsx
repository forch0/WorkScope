import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { useAuth } from "../lib/auth";
import { ApiError } from "../lib/api";
import { Button, Card, Field, Input } from "../components/ui";

const schema = z.object({
  organisation: z.string().min(1, "Organisation slug is required"),
  email: z.string().email("Enter a valid email"),
  password: z.string().min(1, "Password is required"),
});
type Form = z.infer<typeof schema>;

export function LoginPage() {
  const { user, login } = useAuth();
  const navigate = useNavigate();
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<Form>({
    resolver: zodResolver(schema),
    defaultValues: { organisation: "acme" },
  });

  if (user) return <Navigate to="/app" replace />;

  const onSubmit = handleSubmit(async (values) => {
    try {
      await login(values.organisation, values.email, values.password);
      navigate("/app", { replace: true });
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Sign-in failed");
    }
  });

  return (
    <div className="convergence-wash flex min-h-screen items-center justify-center bg-bg p-4">
      <div className="w-full max-w-sm">
        <Link to="/" className="mb-6 flex items-center justify-center gap-2">
          <span className="brand-gradient inline-block size-6 rounded-[6px]" aria-hidden />
          <span className="text-lg font-semibold tracking-tight">WorkScope</span>
        </Link>
        <Card className="p-6">
          <h1 className="text-xl font-semibold tracking-tight">Sign in</h1>
          <p className="mt-1 text-sm text-fg-2">to your organisation's workspace</p>
          <form onSubmit={onSubmit} className="mt-5 space-y-4" noValidate>
            <Field label="Organisation" htmlFor="organisation" error={errors.organisation?.message}>
              <Input id="organisation" autoComplete="organization" {...register("organisation")} />
            </Field>
            <Field label="Email" htmlFor="email" error={errors.email?.message}>
              <Input id="email" type="email" autoComplete="email" {...register("email")} />
            </Field>
            <Field label="Password" htmlFor="password" error={errors.password?.message}>
              <Input id="password" type="password" autoComplete="current-password" {...register("password")} />
            </Field>
            <Button type="submit" className="w-full" disabled={isSubmitting}>
              {isSubmitting ? "Signing in…" : "Sign in"}
            </Button>
          </form>
          <p className="mt-4 border-t border-line pt-4 text-center font-mono text-xs text-fg-3">
            demo: acme · admin@acme.test · workscope-dev
          </p>
        </Card>
      </div>
    </div>
  );
}
