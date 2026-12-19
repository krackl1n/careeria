import { revision } from "../src/domain/legal";
import { it, expect } from "vitest";
import { execFileSync } from "node:child_process";

it.skipIf(!process.env.TEST_REAL_GATEWAY)(
  "registers with Identity, verifies an email challenge and opens the candidate workspace",
  async () => {
    const jar = new Map<string, string>();
    async function call(
      path: string,
      body?: unknown,
      method = body ? "POST" : "GET",
    ) {
      const res = await fetch("http://127.0.0.1:13000/api/bff/" + path, {
        method,
        headers: {
          cookie: Array.from(jar, ([key, value]) => key + "=" + value).join(
            "; ",
          ),
          "x-csrf-token": jar.get("careeria_csrf") || "",
          ...(body instanceof FormData
            ? {}
            : { "content-type": "application/json" }),
        },
        body: body instanceof FormData ? body : JSON.stringify(body),
      });
      for (const cookie of res.headers.getSetCookie()) {
        const flags = cookie
          .split(";")
          .slice(1)
          .map((flag) => flag.trim().toLowerCase());
        expect(flags).not.toContain("secure");
        const [k, v] = cookie.split(";")[0].split("=");
        jar.set(k, v);
      }
      const json = await res.json();
      expect(res.status, path + " " + json.error?.message).toBeLessThan(300);
      return json;
    }
    async function register() {
      expect((await call("session")).authenticated).toBe(false);
      const email = "web-" + crypto.randomUUID() + "@example.invalid";
      const password = crypto.randomUUID() + "aB1!";
      let result = await call("auth/register", {
        email,
        password,
        termsRevision: revision,
        role: "CANDIDATE",
        givenName: "Александр",
        familyName: "Власов",
      });
      expect(result.step).toBe("emailVerification");
      const code = execFileSync("make", ["-s", "mail"], {
        cwd: "..",
        env: { ...process.env, EMAIL: email },
        encoding: "utf8",
      }).trim();
      expect(code).toMatch(/^\d{6}$/);
      result = await call("auth/continue", { code });
      for (let i = 0; i < 2 && result.step; i++)
        result = await call("auth/continue", { confirm: true });
      expect(result.user.candidateId).toBeTruthy();
      expect((await call("session")).user.id).toBe(result.user.id);
      return { email, password, result };
    }
    const primary = await register();
    const { email, password } = primary;
    let { result } = primary;
    const original = (await call("candidates/me")).profile;
    const changes = {
      displayName: "Александр Власов",
      location: "Казань",
      headline: "Backend engineer",
      about: "Разработка и сопровождение сервисов",
      expectedSalaryNet: 100000,
      searchStatus: original.searchStatus,
      visibility: original.visibility,
      contactVisibility: original.contactVisibility,
    };
    await call("candidates/me", changes, "PATCH");
    expect((await call("candidates/me")).profile).toMatchObject(changes);
    expect(original.candidateId).toMatch(/^[a-f0-9-]{36}$/);
    const saved = execFileSync(
      "docker",
      [
        "exec",
        "careeria-postgres-1",
        "sh",
        "-c",
        'psql -X -U "$POSTGRES_USER" -d candidate -Atc "$1"',
        "sh",
        `SELECT headline, location FROM public.candidate_profiles WHERE id='${original.candidateId}'`,
      ],
      { encoding: "utf8" },
    );
    expect(saved.trim()).toEqual(
      [changes.headline, changes.location].join("|"),
    );
    if (process.env.RECREATE_BFF === "1") {
      execFileSync(
        "docker",
        [
          "compose",
          "-p",
          "careeria",
          "-f",
          "docker-compose.local.yaml",
          "-f",
          "docker-compose.app.yaml",
          "up",
          "--no-deps",
          "--force-recreate",
          "-d",
          "--wait",
          "web",
        ],
        { cwd: ".." },
      );
      await new Promise((resolve) => setTimeout(resolve, 11000));
    }
    const profilePath = "candidates/me";
    const description = await call(profilePath, {
      action: "update_about",
      about: "Мои проекты",
    });
    expect(description.profile).toMatchObject({
      headline: changes.headline,
      about: "Мои проекты",
    });
    await call(profilePath, { action: "update_about", about: changes.about });
    const skill = {
      displayName: "Go",
      selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
    };
    await call(profilePath, { action: "add_skill", ...skill });
    expect((await call(profilePath)).profile.skills).toContainEqual(
      expect.objectContaining({ ...skill, skillKey: "go" }),
    );
    const skillsChanged = await call(profilePath, {
      action: "update_skill",
      originalKey: "go",
      ...skill,
      selfAssessedLevel: "SKILL_LEVEL_EXPERT",
    });
    expect(skillsChanged.profile.skills[0].selfAssessedLevel).toBe(
      "SKILL_LEVEL_EXPERT",
    );
    const education = {
      institution: "Университет",
      degree: "Бакалавр",
      program: "ИСИТ",
      fieldOfStudy: "Информатика",
    };
    const educationAdded = await call(profilePath, {
      action: "add_education",
      ...education,
    });
    const edu = educationAdded.profile.educations[0];
    await call(profilePath, {
      action: "update_education",
      ...edu,
      degree: "Магистр",
    });
    const changed = (await call(profilePath)).profile.educations[0];
    expect(changed).toMatchObject({ ...education, degree: "Магистр" });
    await call(profilePath, { action: "remove_education", ...changed });
    expect((await call(profilePath)).profile.educations).toHaveLength(0);
    const experience = {
      companyName: "Линия данных",
      title: "Developer",
      description: "Integration tests",
    };
    await call(profilePath, {
      action: "add_experience",
      ...experience,
      startYear: 2020,
      endYear: 2023,
    });
    expect((await call(profilePath)).profile.experiences).toContainEqual(
      expect.objectContaining(experience),
    );
    await call(profilePath, { action: "remove_skill", skillKey: "go" });
    expect((await call(profilePath)).profile.skills).toEqual([]);
    const form = new FormData();
    const content = "%PDF-1.4\nCareeria test resume\n%%EOF\n";
    form.set(
      "file",
      new File([content], "cv.pdf", { type: "application/pdf" }),
    );
    const { resume } = await call(profilePath, form);
    const { resumeId } = resume;
    expect(resumeId).toBeTruthy();
    await call(profilePath, { action: "set_primary_resume", resumeId });
    expect((await call(profilePath)).profile.resumes).toContainEqual(
      expect.objectContaining({
        resumeId,
        isPrimary: true,
        downloadable: true,
      }),
    );
    const download = await fetch(
      "http://127.0.0.1:13000/api/bff/resumes/" + resumeId,
      {
        headers: {
          cookie: Array.from(jar, ([key, value]) => key + "=" + value).join(
            "; ",
          ),
        },
      },
    );
    expect(download.status).toBe(200);
    expect(await download.text()).toBe(content);
    await call(profilePath, { action: "delete_resume", resumeId });
    expect((await call(profilePath)).profile.resumes).toEqual([]);
    const removed = await fetch(download.url, {
      headers: {
        cookie: Array.from(jar, ([key, value]) => key + "=" + value).join("; "),
      },
    });
    expect(removed.status).toEqual(404);
    await call("vacancies");
    await call("applications");
    await call("notifications");
    await call("conversations");
    await call("assessments");
    await call("session", undefined, "DELETE");
    expect((await call("session")).authenticated).toBe(false);
    jar.clear();
    await call("session");
    result = await call("auth/login", {
      identifier: email,
      password,
      portalSide: "CANDIDATE",
    });
    for (let i = 0; i < 2 && result.step; i++)
      result = await call("auth/continue", { confirm: true });
    expect(result.user.candidateId).toBe(original.candidateId);
    expect((await call("candidates/me")).profile).toMatchObject(changes);
    await call("candidates/me", {
      action: "set_visibility",
      visibility: "PROFILE_VISIBILITY_PRIVATE",
    });
    await call("candidates/me", { action: "hide_contacts" });
    expect((await call("candidates/me")).profile).toMatchObject({
      visibility: "PROFILE_VISIBILITY_PRIVATE",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
      headline: changes.headline,
    });
    const request = {
      action: "create_company",
      requestId: crypto.randomUUID(),
      name: "Команда " + crypto.randomUUID().slice(0, 8),
      termsRevision: revision,
    };
    const owner = (await call("session", request)).user;
    expect(owner).toMatchObject({
      role: "COMPANY_ADMIN",
      companyRole: "OWNER",
      companyName: request.name,
    });
    expect((await call("session", request)).user.companyId).toBe(
      owner.companyId,
    );
    const company = (await call("admin")).company;
    expect(company.verification).toBe("UNVERIFIED");
    const details = {
      name: company.name,
      description: "Автоматическая проверка",
      website: "https://example.invalid",
      country: "RU",
      legalName: company.name,
      registrationNumber: "0000000000000",
    };
    await call(
      "admin",
      {
        action: "update_company_profile",
        version: company.version,
        ...details,
      },
      "PATCH",
    );
    const savedCompany = (await call("admin")).company;
    expect(savedCompany).toMatchObject(details);
    await call("admin", {
      action: "submit_verification",
      version: savedCompany.version,
    });
    const pendingCompany = await call("admin");
    expect(pendingCompany.company.verification).toBe("PENDING");
    expect(pendingCompany.auditEvents[0].badgeLabel).toBe("На проверке");
    expect(
      (await call("session", { workspace: "personal" })).user.candidateId,
    ).toBe(original.candidateId);
    expect(
      (await call("session", { workspace: owner.companyId })).user.companyRole,
    ).toBe("OWNER");
    const switchJar = (saved: Map<string, string>) => {
      jar.clear();
      for (const [key, value] of saved) jar.set(key, value);
    };
    const vacancy = {
      title: "Инженер данных",
      requiredExperienceYears: 3,
      description:
        "<p>Разработка <strong>аналитических витрин</strong> и поддержка качества данных в команде.</p><script>hidden</script>",
      skills: [
        { skillKey: "go", displayName: "Go" },
        { skillKey: "sql", displayName: "SQL" },
      ],
      salaryMin: 140000,
      salaryMax: 210000,
      location: "Самара",
      seniority: "SENIORITY_LEVEL_MIDDLE",
      specialization: "ANALYTICS",
      workFormat: "WORK_FORMAT_REMOTE",
    };
    const draft = (await call("vacancies", vacancy)).vacancy;
    expect(draft.requiredExperienceYears).toBe(3);
    expect(draft.description).toContain("<strong>");
    expect(draft.description).not.toContain("hidden");
    expect(draft.status).toBe("VACANCY_STATUS_DRAFT");
    const vacancyPath = "vacancies/" + draft.vacancyId;
    const updated = (
      await call(
        vacancyPath,
        {
          ...vacancy,
          requiredExperienceYears: 2,
          title: "Инженер витрин данных",
          expectedVersion: draft.version,
          publish: true,
        },
        "PATCH",
      )
    ).vacancy;
    expect(updated).toMatchObject({
      requiredExperienceYears: 2,
      status: "VACANCY_STATUS_PUBLISHED",
      title: "Инженер витрин данных",
    });
    expect((await call("vacancies?view=company")).vacancies).toHaveLength(1);
    const lifecycle = async (lifecycleAction: string) =>
      (await call(vacancyPath, { lifecycleAction }, "PATCH")).vacancy.status;
    expect(await lifecycle("archive")).toBe("VACANCY_STATUS_ARCHIVED");
    expect(await lifecycle("restore")).toBe("VACANCY_STATUS_PUBLISHED");
    const ownerJar = new Map(jar);
    jar.clear();
    const peer = await register();
    async function uploadResume(name: string, text: string) {
      const upload = new FormData();
      upload.set("file", new File([text], name, { type: "application/pdf" }));
      const { resume } = await call(profilePath, upload);
      const { profile } = await call(profilePath);
      return profile.resumes.find(
        (r: { resumeId: string }) => r.resumeId === resume.resumeId,
      );
    }
    const originalContent = "%PDF-1.4\nSubmitted resume\n%%EOF\n";
    const submitted = await uploadResume("original.pdf", originalContent);
    const replacement = await uploadResume("replacement.pdf", content);
    const coverLetter = "Пишу запросы на SQL.\nГотова показать пример.";
    const submission = {
      vacancyId: draft.vacancyId,
      resumeId: submitted.resumeId,
      resumeVersionId: submitted.activeVersionId,
      coverLetter,
    };
    expect(submission.resumeVersionId).toBeTruthy();
    await expect(
      call("applications", {
        ...submission,
        resumeVersionId: replacement.activeVersionId,
      }),
    ).rejects.toThrow(/400/);
    await call(profilePath, {
      action: "set_primary_resume",
      resumeId: submitted.resumeId,
    });
    const application = (await call("applications", submission)).application;
    await call(profilePath, {
      action: "set_primary_resume",
      resumeId: replacement.resumeId,
    });
    expect((await call(profilePath)).profile.resumes).toContainEqual(
      expect.objectContaining({
        resumeId: replacement.resumeId,
        isPrimary: true,
      }),
    );
    const applicationPath = "applications/" + application.applicationId;
    const edit = {
      action: "edit_submission",
      expectedRevision: "1",
      coverLetter: "Новое письмо",
      resumeId: replacement.resumeId,
      resumeVersionId: replacement.activeVersionId,
    };
    await call(applicationPath, edit, "PATCH");
    expect((await call(applicationPath)).application).toMatchObject({
      submissionRevision: "2",
      coverLetter: edit.coverLetter,
      resumeVersionId: edit.resumeVersionId,
      companyName: updated.companyName,
    });
    await expect(call(applicationPath, edit, "PATCH")).rejects.toThrow(/409/);
    await call(
      applicationPath,
      { ...submission, action: "edit_submission", expectedRevision: "2" },
      "PATCH",
    );
    const topic = "conversations?vacancyId=" + draft.vacancyId;
    const question = await call("conversations", {
      vacancyId: draft.vacancyId,
      body: "Как устроена работа в команде?",
    });
    expect((await call(topic)).conversations[0]).toMatchObject({
      conversationId: question.conversationId,
      vacancyTitle: updated.title,
      companyName: updated.companyName,
    });
    expect((await call("applications")).applications[0].currentStage).toBe(
      "APPLIED",
    );
    expect((await call(applicationPath)).application.candidateId).toBe(
      peer.result.user.candidateId,
    );
    await expect(
      call(
        applicationPath,
        { toStage: "SCREENING", reason: "Нельзя перевести себя" },
        "PATCH",
      ),
    ).rejects.toThrow(/403/);
    const peerJar = new Map(jar);
    switchJar(ownerJar);
    expect((await call("applications")).applications[0].applicationId).toBe(
      application.applicationId,
    );
    await call("conversations", {
      conversationId: question.conversationId,
      body: "Работаем удалённо",
    });
    await expect(
      call(applicationPath, { ...edit, expectedRevision: "3" }, "PATCH"),
    ).rejects.toThrow(/403/);
    const employerCopy = (await call(applicationPath)).application;
    expect(employerCopy).toMatchObject(submission);
    const downloadSubmitted = () =>
      fetch("http://127.0.0.1:13000/api/bff/" + applicationPath + "/resume", {
        headers: {
          cookie: Array.from(jar, ([k, v]) => k + "=" + v).join("; "),
        },
      });
    const attachment = await downloadSubmitted();
    expect(attachment.status).toBe(200);
    expect(await attachment.text()).toBe(originalContent);
    expect(
      (
        await call(
          applicationPath,
          { toStage: "SCREENING", reason: "Резюме получено" },
          "PATCH",
        )
      ).application.currentStage,
    ).toBe("SCREENING");
    await expect(
      call(
        applicationPath,
        { action: "withdraw", reason: "Чужой отклик" },
        "PATCH",
      ),
    ).rejects.toThrow(/403/);
    jar.clear();
    const manager = await register();
    const managerJar = new Map(jar);
    switchJar(ownerJar);
    const reviewInvitation = (
      await call("admin", {
        action: "invite_member",
        requestId: crypto.randomUUID(),
        identityId: manager.result.user.id,
        role: "HIRING_MANAGER",
      })
    ).invitation;
    switchJar(managerJar);
    await call("session", {
      action: "accept_invitation",
      code: owner.companyId + "/" + reviewInvitation.id,
    });
    const reviewerJar = new Map(jar);
    expect((await call("applications")).applications).toHaveLength(0);
    const review = (action: string) =>
      call(applicationPath, { action }, "PATCH");
    switchJar(ownerJar);
    expect((await review("request_review")).application.reviewStatus).toBe(
      "REQUESTED",
    );
    await expect(review("manager_approve")).rejects.toThrow(/403/);
    switchJar(peerJar);
    await expect(review("manager_approve")).rejects.toThrow(/403/);
    switchJar(reviewerJar);
    expect((await call("applications")).applications[0].applicationId).toBe(
      application.applicationId,
    );
    expect(await (await downloadSubmitted()).text()).toBe(originalContent);
    expect((await review("manager_approve")).application.managerApproved).toBe(
      true,
    );
    await expect(review("manager_decline")).rejects.toThrow(/409/);
    switchJar(ownerJar);
    expect((await call(applicationPath)).application.managerApproved).toBe(
      true,
    );
    switchJar(peerJar);
    expect(
      (
        await call(
          applicationPath,
          { action: "withdraw", reason: "Выбрана другая вакансия" },
          "PATCH",
        )
      ).application.currentStage,
    ).toBe("WITHDRAWN");
    switchJar(reviewerJar);
    expect((await call("applications")).applications).toHaveLength(0);
    switchJar(ownerJar);
    expect([403, 404]).toContain((await downloadSubmitted()).status);
    // A withdrawn application remains closed when the same candidate applies again.
    switchJar(peerJar);
    expect((await call(topic)).conversations[0].messages.at(-1).body).toBe(
      "Работаем удалённо",
    );
    await call(
      applicationPath,
      { action: "hide_submission", expectedRevision: "3" },
      "PATCH",
    );
    expect((await call("applications")).applications).toHaveLength(0);
    const second = (await call("applications", submission)).application;
    expect(second.applicationId).not.toBe(application.applicationId);
    const nextPath = "applications/" + second.applicationId;
    const update = (body: unknown) => call(nextPath, body, "PATCH");
    switchJar(ownerJar);
    await update({ toStage: "SCREENING", reason: "Подтверждён опыт" });
    await update({ action: "request_review" });
    switchJar(reviewerJar);
    await update({ action: "manager_approve" });
    switchJar(ownerJar);
    const start = new Date(Date.now() + 300000).toISOString();
    const { interview } = await update({
      toStage: "INTERVIEW",
      reason: "Техническая оценка",
      scheduledAt: start,
      meetingFormat: "ONLINE_LIVEKIT",
    });
    const meetingPath = "interviews/" + interview.interviewId;
    expect(Date.parse(interview.scheduledAt)).toBe(Date.parse(start));
    expect(interview.durationMinutes).toBe(60);
    const feedback = { score: 4, notes: "Проверены граничные условия" };
    switchJar(peerJar);
    expect((await call(nextPath)).interview.interviewId).toBe(
      interview.interviewId,
    );
    await expect(call(meetingPath + "/finish", feedback)).rejects.toThrow(
      /403/,
    );
    switchJar(ownerJar);
    const proposal = {
      action: "create_offer",
      grade: "Middle",
      salaryNet: 180000,
      expiresAt: new Date(Date.now() + 7 * 86400000).toISOString(),
    };
    await expect(update(proposal)).rejects.toThrow(/400|409/);
    await call(meetingPath + "/finish", feedback);
    expect((await update(proposal)).application.currentStage).toBe(
      "OFFER_PENDING",
    );
    switchJar(peerJar);
    expect((await call(nextPath)).offer).toMatchObject({
      status: "SENT",
      salaryNet: 180000,
    });
    expect(
      (await update({ action: "accept_offer" })).application.currentStage,
    ).toBe("OFFER_ACCEPTED");
    switchJar(ownerJar);
    expect((await call(nextPath)).offer.status).toBe("ACCEPTED");

    const invite = async () =>
      (
        await call("admin", {
          action: "invite_member",
          requestId: crypto.randomUUID(),
          identityId: peer.result.user.id,
          role: "RECRUITER",
        })
      ).invitation;
    const revoked = await invite();
    await call("admin", {
      action: "revoke_invitation",
      memberId: revoked.id,
      version: revoked.version,
    });
    const pending = await invite();
    expect((await call("admin")).members).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ memberId: pending.id, status: "INVITED" }),
      ]),
    );
    switchJar(peerJar);
    expect(
      (
        await call("session", {
          action: "accept_invitation",
          code: owner.companyId + "/" + pending.id,
        })
      ).user.companyRole,
    ).toBe("RECRUITER");
    const staffJar = new Map(jar);
    expect((await call("vacancies?view=company")).vacancies).toHaveLength(1);
    switchJar(ownerJar);
    async function changeMember(
      change: Record<string, string>,
      identityId = peer.result.user.id,
    ) {
      const row = (await call("admin")).members.find(
        (m: { identityId: string }) => m.identityId === identityId,
      );
      await call(
        "admin",
        {
          action: "update_member_role",
          memberId: row.memberId,
          version: row.version,
          ...change,
        },
        "PATCH",
      );
    }
    await changeMember({ status: "REMOVED" }, manager.result.user.id);
    await changeMember({ role: "HIRING_MANAGER" });
    async function verifyRevokedAccess() {
      switchJar(staffJar);
      await expect(call("vacancies?view=company")).rejects.toThrow(/403/);
      switchJar(ownerJar);
    }
    await verifyRevokedAccess();
    await changeMember({ role: "RECRUITER" });
    await changeMember({ status: "SUSPENDED" });
    await verifyRevokedAccess();
    await changeMember({ status: "ACTIVE" });
    switchJar(staffJar);
    expect((await call("vacancies?view=company")).vacancies).toHaveLength(1);
    switchJar(ownerJar);
    await changeMember({ status: "REMOVED" });
    await verifyRevokedAccess();
    expect((await call("admin")).members).toHaveLength(1);
    expect(await lifecycle("close")).toBe("VACANCY_STATUS_CLOSED");
    await call("session", undefined, "DELETE");
  },
  90000,
);
