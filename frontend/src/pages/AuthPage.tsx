import { useMutation } from "@tanstack/react-query";
import type { FormEvent } from "react";
import { Link, Navigate } from "react-router";
import { api } from "../api/client";
import { setSession, useSession } from "../api/session";
import type { Session } from "../api/types";
import {
  buttonClass,
  ErrorText,
  Field,
  inputClass,
  secondaryClass,
} from "../components/ui";
import { FooterLinks } from "../components/FooterLinks";

export function AuthPage({ mode }: { mode: "login" | "register" }) {
  const session = useSession();
  const isRegister = mode === "register";
  const auth = useMutation({
    mutationFn: (body: Record<string, unknown>) =>
      api<Session>(`/auth/${mode}`, { method: "POST", body }),
    onSuccess: setSession,
  });

  if (session) return <Navigate to="/dashboard" replace />;

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    auth.mutate(Object.fromEntries(new FormData(e.currentTarget)));
  };

  return (
    <div className="min-h-screen md:grid md:grid-cols-2">
      <aside className="hidden flex-col justify-between bg-primary p-12 text-on-primary md:flex">
        <span className="flex items-center gap-2 text-xl font-bold tracking-tight">
          <span
            aria-hidden
            className="grid size-9 place-items-center rounded-xl bg-on-primary text-primary"
          >
            R
          </span>
          Rakenlabs
        </span>
        <div>
          <p className="max-w-md text-4xl leading-tight font-bold tracking-tight">
            Jalankan aplikasi dan AI Anda tanpa pusing server.
          </p>
          <p className="mt-4 max-w-md text-lg opacity-85">
            Deploy Pod dalam hitungan detik, pakai satu API key untuk banyak
            model, bayar sesuai pemakaian.
          </p>
        </div>
        <p className="text-sm opacity-75">Saldo prabayar, tanpa kontrak.</p>
      </aside>
      <main className="mx-auto flex w-full max-w-md flex-col justify-center px-6 py-12">
        <h1 className="mb-6 text-2xl font-bold md:hidden">Rakenlabs</h1>
        <h2 className="mb-1 text-3xl font-bold tracking-tight">
          {isRegister ? "Buat akun baru" : "Selamat datang kembali"}
        </h2>
        <p className="mb-6 text-slate-500">
          {isRegister
            ? "Gratis, tinggal isi tiga kolom."
            : "Masuk untuk melanjutkan."}
        </p>
        <div>
          <form onSubmit={submit} className="space-y-3">
            {isRegister && (
              <Field label="Nama">
                <input
                  name="name"
                  required
                  autoComplete="name"
                  className={inputClass}
                />
              </Field>
            )}
            <Field label="Email">
              <input
                name="email"
                type="email"
                required
                autoComplete="email"
                className={inputClass}
              />
            </Field>
            <Field label="Password">
              <input
                name="password"
                type="password"
                required
                minLength={8}
                autoComplete={isRegister ? "new-password" : "current-password"}
                className={inputClass}
              />
            </Field>
            <ErrorText error={auth.error} />
            <button
              className={`${buttonClass} w-full`}
              disabled={auth.isPending}
            >
              {isRegister ? "Daftar" : "Masuk"}
            </button>
          </form>
          <p className="mt-4 mb-2 text-center text-sm text-slate-500">
            {isRegister ? "Sudah punya akun?" : "Belum punya akun?"}
          </p>
          <Link
            className={`${secondaryClass} block text-center`}
            to={isRegister ? "/login" : "/register"}
          >
            {isRegister ? "Masuk" : "Daftar akun"}
          </Link>
        </div>
        {import.meta.env.VITE_USE_MOCKS === "true" && (
          <p className="mt-3 text-center text-xs text-slate-500">
            Mode mock: demo@rakenlabs.test, password apa saja (min. 8 karakter).
          </p>
        )}
        <FooterLinks className="mt-8" />
      </main>
    </div>
  );
}
