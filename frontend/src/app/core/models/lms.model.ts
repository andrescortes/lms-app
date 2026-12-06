import { CEFRCode } from './auth.model';

export interface CEFRLevel {
  code: CEFRCode;
  name: string;
  description: string;
  rank_order: number;
  unlocked: boolean;
  is_current: boolean;
}

export interface LevelsResponse {
  user_id: string;
  current_level: CEFRCode;
  levels: CEFRLevel[];
}

export interface Course {
  code: string;
  title: string;
  description: string;
  language: string;
  cefr_level: CEFRCode;
  unit_count: number;
}

export interface CourseUnit {
  id: string;
  title: string;
  description: string;
  order_index: number;
  lesson_count: number;
}

export interface CourseDetail extends Course {
  units: CourseUnit[];
}

export interface CoursesResponse {
  user_id: string;
  current_level: CEFRCode;
  courses: Course[];
}

export interface CourseDetailResponse {
  user_id: string;
  course: CourseDetail;
}
