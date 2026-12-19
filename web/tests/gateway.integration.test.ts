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
    const skill = {
      displayName: "Go",
      selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
    };
    await call(profilePath, { action: "add_skill", ...skill });
    expect((await call(profilePath)).profile.skills).toContainEqual(
      expect.objectContaining({ ...skill, skillKey: "go" }),
    );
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
    switchJar(ownerJar);
    expect([403, 404]).toContain((await downloadSubmitted()).status);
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
    async function changeMember(change: Record<string, string>) {
      const row = (await call("admin")).members.find(
        (m: { identityId: string }) => m.identityId === peer.result.user.id,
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
