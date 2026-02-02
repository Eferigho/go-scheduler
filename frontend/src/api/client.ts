import {
  SchedulerServiceClientImpl,
  GrpcWebImpl,
  type Appointment,
  type CreateAppointmentResponse,
  type ListAppointmentsResponse,
  GrpcWebError,
} from '../generated/scheduler';

// In dev we use the Vite proxy so requests stay same-origin; in prod we hit the backend directly
const GRPC_HOST =
  import.meta.env.VITE_GRPC_URL ||
  (import.meta.env.DEV ? window.location.origin : 'http://localhost:8080');

const rpc = new GrpcWebImpl(GRPC_HOST, {
  debug: false,
});
const client = new SchedulerServiceClientImpl(rpc);

export type { Appointment };

export type CreateAppointmentRequest = {
  title: string;
  description: string;
  start_time: number;
  end_time: number;
  user_id: string;
};

export async function createAppointment(req: CreateAppointmentRequest): Promise<Appointment> {
  const resp: CreateAppointmentResponse = await client.CreateAppointment({
    title: req.title,
    description: req.description,
    startTime: req.start_time,
    endTime: req.end_time,
    userId: req.user_id,
  });
  if (!resp.appointment) {
    throw new Error("Something went wrong—please try again.");
  }
  return resp.appointment;
}

export async function listAppointments(params?: {
  user_id?: string;
  from_time?: number;
  to_time?: number;
}): Promise<Appointment[]> {
  const resp: ListAppointmentsResponse = await client.ListAppointments({
    userId: params?.user_id ?? '',
    fromTime: params?.from_time ?? 0,
    toTime: params?.to_time ?? 0,
  });
  return resp.appointments ?? [];
}

export async function deleteAppointment(id: string): Promise<void> {
  await client.DeleteAppointment({ id });
}

export function isConflictError(err: unknown): boolean {
  return err instanceof GrpcWebError && err.code === 6; // ALREADY_EXISTS
}
