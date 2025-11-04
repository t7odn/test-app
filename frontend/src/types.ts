export interface Employee {
  id: string;
  name: string;
}

export interface Shift {
  id: string;
  employee_id: string;
  date: string;
  start_time: string;
  end_time: string;
  position: string;
}

export interface ShiftRequest {
  employee_id: string;
  date: string;
  start_time: string;
  end_time: string;
  position: string;
}
