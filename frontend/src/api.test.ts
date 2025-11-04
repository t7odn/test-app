import { describe, it, expect, vi, beforeEach } from 'vitest';
import { api } from './api';

global.fetch = vi.fn();

describe('API', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('getEmployees', () => {
    it('fetches employees successfully', async () => {
      const mockEmployees = [
        { id: '1', name: '田中太郎' },
        { id: '2', name: '佐藤花子' },
      ];

      vi.mocked(fetch).mockResolvedValueOnce({
        ok: true,
        json: async () => mockEmployees,
      } as Response);

      const result = await api.getEmployees();
      expect(result).toEqual(mockEmployees);
      expect(fetch).toHaveBeenCalledWith('http://localhost:8080/api/employees');
    });

    it('throws error on failed fetch', async () => {
      vi.mocked(fetch).mockResolvedValueOnce({
        ok: false,
      } as Response);

      await expect(api.getEmployees()).rejects.toThrow('Failed to fetch employees');
    });
  });

  describe('createShift', () => {
    it('creates a shift successfully', async () => {
      const mockShift = {
        employee_id: '1',
        date: '2025-11-05',
        start_time: '09:00',
        end_time: '17:00',
        position: 'レジ',
      };

      const mockResponse = { id: 'shift-1', ...mockShift };

      vi.mocked(fetch).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      } as Response);

      const result = await api.createShift(mockShift);
      expect(result).toEqual(mockResponse);
    });
  });

  describe('deleteShift', () => {
    it('deletes a shift successfully', async () => {
      vi.mocked(fetch).mockResolvedValueOnce({
        ok: true,
      } as Response);

      await expect(api.deleteShift('shift-1')).resolves.toBeUndefined();
      expect(fetch).toHaveBeenCalledWith(
        'http://localhost:8080/api/shifts/shift-1',
        { method: 'DELETE' }
      );
    });
  });
});
