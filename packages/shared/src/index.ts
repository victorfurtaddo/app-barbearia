export type AppointmentStatus = "pending" | "confirmed" | "cancelled" | "completed" | "no_show";
export type AppointmentSource = "whatsapp_ai" | "dashboard" | "manual" | "google_calendar";

export interface WhatsAppWebhookPayload {
  instance: string;
  phone: string;
  name?: string;
  message: string;
  message_type: "text" | "image" | "audio";
  provider_message_id?: string;
}

