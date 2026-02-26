# GCP VPC
resource "google_compute_network" "scheduler_network" {
  name                    = "scheduler-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "scheduler_subnet" {
  name          = "scheduler-subnet"
  ip_cidr_range = "10.0.1.0/24"
  network       = google_compute_network.scheduler_network.id
  region        = "us-central1"
}

# Service Account with Least Privilege
resource "google_service_account" "scheduler_sa" {
  account_id   = "scheduler-sa"
  display_name = "Scheduler Service Account"
}

resource "google_project_iam_member" "scheduler_log_writer" {
  project = "your-project-id"
  role    = "roles/logging.logWriter"
  member  = "serviceAccount:${google_service_account.scheduler_sa.email}"
}

# Firewall rule
resource "google_compute_firewall" "allow_scheduler" {
  name    = "allow-scheduler"
  network = google_compute_network.scheduler_network.name
  allow {
    protocol = "tcp"
    ports    = ["8080"]
  }
  source_ranges = ["0.0.0.0/0"]
}
