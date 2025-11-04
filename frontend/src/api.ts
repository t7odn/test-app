import { Employee, Shift, ShiftRequest } from './types';

const API_BASE_URL = 'http://localhost:8080/api';

export const api = {
  // Employee endpoints
  async getEmployees(): Promise<Employee[]> {
    const response = await fetch(`${API_BASE_URL}/employees`);
    if (!response.ok) throw new Error('Failed to fetch employees');
    return response.json();
  },

  async createEmployee(name: string): Promise<Employee> {
    const response = await fetch(`${API_BASE_URL}/employees`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    });
    if (!response.ok) throw new Error('Failed to create employee');
    return response.json();
  },

  // Shift endpoints
  async getShifts(): Promise<Shift[]> {
    const response = await fetch(`${API_BASE_URL}/shifts`);
    if (!response.ok) throw new Error('Failed to fetch shifts');
    return response.json();
  },

  async createShift(shift: ShiftRequest): Promise<Shift> {
    const response = await fetch(`${API_BASE_URL}/shifts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(shift),
    });
    if (!response.ok) throw new Error('Failed to create shift');
    return response.json();
  },

  async updateShift(id: string, shift: ShiftRequest): Promise<Shift> {
    const response = await fetch(`${API_BASE_URL}/shifts/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(shift),
    });
    if (!response.ok) throw new Error('Failed to update shift');
    return response.json();
  },

  async deleteShift(id: string): Promise<void> {
    const response = await fetch(`${API_BASE_URL}/shifts/${id}`, {
      method: 'DELETE',
    });
    if (!response.ok) throw new Error('Failed to delete shift');
  },
};
