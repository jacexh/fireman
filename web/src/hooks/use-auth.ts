import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { api } from "@/lib/api-client";
import { useAuthStore } from "@/stores/auth-store";
import type { LoginRequest, RegisterRequest, UserToken } from "@/types/api";

export function useLogin() {
  const setAuth = useAuthStore((s) => s.setAuth);
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (data: LoginRequest) => {
      const res = await api.post<UserToken>("/api/v1/auth/login", data);
      return res.data!;
    },
    onSuccess: (data) => {
      setAuth(data.token, data.userId, data.username, data.email);
      navigate("/");
    },
  });
}

export function useRegister() {
  const setAuth = useAuthStore((s) => s.setAuth);
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (data: RegisterRequest) => {
      const res = await api.post<UserToken>("/api/v1/auth/register", data);
      return res.data!;
    },
    onSuccess: (data) => {
      setAuth(data.token, data.userId, data.username, data.email);
      navigate("/");
    },
  });
}

export function useLogout() {
  const logout = useAuthStore((s) => s.logout);
  const navigate = useNavigate();

  return () => {
    logout();
    navigate("/login");
  };
}
