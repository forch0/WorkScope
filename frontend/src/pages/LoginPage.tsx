import { Button, Card, Input } from "@heroui/react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Navigate, useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { useAuth } from "../lib/auth";
import { ApiError } from "../lib/api";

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

  if (user) return <Navigate to="/" replace />;

  const onSubmit = handleSubmit(async (values) => {
    try {
      await login(values.organisation, values.email, values.password);
      navigate("/", { replace: true });
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Sign-in failed");
    }
  });

  return (
    <div className="flex min-h-screen items-center justify-center bg-background p-4">
      <Card className="w-full max-w-sm">
        <Card.Header className="p-6 pb-0">
          <Card.Title className="text-xl">WorkScope</Card.Title>
          <Card.Description>Sign in to your organisation</Card.Description>
        </Card.Header>
        <Card.Content className="p-6">
          <form onSubmit={onSubmit} className="space-y-4" noValidate>
            <div className="space-y-1">
              <label htmlFor="organisation" className="text-sm font-medium">
                Organisation
              </label>
              <Input id="organisation" autoComplete="organization" {...register("organisation")} />
              {errors.organisation && (
                <p className="text-xs text-danger">{errors.organisation.message}</p>
              )}
            </div>
            <div className="space-y-1">
              <label htmlFor="email" className="text-sm font-medium">
                Email
              </label>
              <Input id="email" type="email" autoComplete="email" {...register("email")} />
              {errors.email && (
                <p className="text-xs text-danger">{errors.email.message}</p>
              )}
            </div>
            <div className="space-y-1">
              <label htmlFor="password" className="text-sm font-medium">
                Password
              </label>
              <Input id="password" type="password" autoComplete="current-password" {...register("password")} />
              {errors.password && (
                <p className="text-xs text-danger">{errors.password.message}</p>
              )}
            </div>
            <Button type="submit" className="w-full" isDisabled={isSubmitting}>
              {isSubmitting ? "Signing in…" : "Sign in"}
            </Button>
          </form>
        </Card.Content>
      </Card>
    </div>
  );
}
