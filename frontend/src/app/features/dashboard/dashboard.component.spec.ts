import { provideHttpClient } from '@angular/common/http';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';
import { Course, CourseDetail, CourseUnit } from '../../core/models/lms.model';
import { LmsApiService } from '../../core/services/lms-api.service';
import { DashboardComponent } from './dashboard.component';

/** Test view of the component's protected state (signals are read-only from outside). */
interface DashboardState {
  courses: () => Course[];
  courseDetail: () => CourseDetail | null;
  pathUnits: () => CourseUnit[];
  coursesError: () => string | null;
}

function stateOf(component: DashboardComponent): DashboardState {
  return component as unknown as DashboardState;
}

const testUnits: CourseUnit[] = [
  {
    id: 'en-a1-u1',
    title: 'Unit 1 · Greetings & Introductions',
    description: 'Say hello and introduce yourself',
    order_index: 1,
    lesson_count: 4,
  },
];

const testCourse: Course = {
  code: 'ENGLISH-A1',
  title: 'English A1 — Foundations',
  description: 'Start your English journey',
  language: 'en',
  cefr_level: 'A1',
  unit_count: 1,
};

const testCourseDetail: CourseDetail = {
  ...testCourse,
  units: testUnits,
};

describe('DashboardComponent', () => {
  let component: DashboardComponent;
  let fixture: ComponentFixture<DashboardComponent>;
  let lmsApiMock: {
    getLevels: ReturnType<typeof vi.fn>;
    getCourses: ReturnType<typeof vi.fn>;
    getCourse: ReturnType<typeof vi.fn>;
  };

  beforeEach(async () => {
    lmsApiMock = {
      getLevels: vi.fn(() =>
        of({
          user_id: 'test-user',
          current_level: 'A1' as const,
          levels: [],
        })
      ),
      getCourses: vi.fn(() =>
        of({
          user_id: 'test-user',
          current_level: 'A1' as const,
          courses: [testCourse],
        })
      ),
      getCourse: vi.fn(() => of({ user_id: 'test-user', course: testCourseDetail })),
    };

    await TestBed.configureTestingModule({
      imports: [DashboardComponent],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        {
          provide: LmsApiService,
          useValue: lmsApiMock,
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(DashboardComponent);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should load courses for the student level', () => {
    expect(lmsApiMock.getCourses).toHaveBeenCalled();
    expect(stateOf(component).courses().length).toBe(1);
    expect(stateOf(component).courses()[0].code).toBe('ENGLISH-A1');
  });

  it('should load the course detail matching the current level', () => {
    expect(lmsApiMock.getCourse).toHaveBeenCalledWith('ENGLISH-A1');
    expect(stateOf(component).courseDetail()?.code).toBe('ENGLISH-A1');
    expect(stateOf(component).pathUnits().length).toBe(1);
  });

  it('should render the learning path with unit titles', () => {
    const html = fixture.nativeElement as HTMLElement;
    expect(html.textContent).toContain('Unit 1 · Greetings & Introductions');
    expect(html.textContent).toContain('4 lessons');
  });

  it('should mark the first unit as the starting point', () => {
    const html = fixture.nativeElement as HTMLElement;
    expect(html.textContent).toContain('Start here');
  });

  it('should set coursesError when the courses request fails', async () => {
    TestBed.resetTestingModule();
    await TestBed.configureTestingModule({
      imports: [DashboardComponent],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        {
          provide: LmsApiService,
          useValue: {
            getLevels: () => of({ user_id: 'u', current_level: 'A1' as const, levels: [] }),
            getCourses: () => throwError(() => new Error('network')),
            getCourse: () => of({ user_id: 'u', course: { ...testCourse, units: [] } }),
          },
        },
      ],
    }).compileComponents();

    const failFixture = TestBed.createComponent(DashboardComponent);
    await failFixture.whenStable();

    const failState = stateOf(failFixture.componentInstance);
    expect(failState.coursesError()).toBeTruthy();
    expect(failState.courses().length).toBe(0);
  });
});
